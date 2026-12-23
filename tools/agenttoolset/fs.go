package agenttoolset

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/securefs"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/worklease"
)

// defaultMaxFileBytes is the edit size cap used when
// AgentToolContext.MaxFileBytes is unset (zero).
const defaultMaxFileBytes = 256 * 1024

// defaultMaxReadBytes is lower, because the API cuts a longer result without saying how to read the rest.
const defaultMaxReadBytes = 110_000

// Images and PDFs have their own caps, because the text caps would refuse most real ones.
const (
	defaultMaxImageBase64Bytes = 5 * 1024 * 1024
	defaultMaxPDFBytes         = 20 * 1024 * 1024
)

// readChunkBytes is how much readRange reads from the file at a time.
const readChunkBytes = 64 * 1024

// maxBytes is the cap to use: def if none is configured, and as good as none if
// it is negative.
func maxBytes(configured, def int64) int64 {
	if configured < 0 {
		return math.MaxInt64 - 1
	}
	return cmp.Or(configured, def)
}

// BetaReadTool returns an anthropic.BetaTool that reads file contents under
// env.Workdir or an allowed root. Text files return as a text block. Images and
// PDFs return as a base64 image or document block.
func BetaReadTool(env *AgentToolContext) anthropic.BetaTool {
	return &funcTool{
		name:        "read",
		description: "Read a UTF-8 text, image, or PDF file rooted at the workdir.",
		schema: objectSchema(map[string]any{
			"file_path": prop("string", "Path of the file to read, rooted at the workdir (absolute paths inside it are allowed)."),
			"view_range": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "integer"},
				"description": "[start_line, end_line] 1-indexed inclusive",
			},
		}, "file_path"),
		env: env,
		run: execRead,
	}
}

// BetaWriteTool returns an anthropic.BetaTool that writes file contents under
// env.Workdir or an allowed root, creating parent directories as needed.
func BetaWriteTool(env *AgentToolContext) anthropic.BetaTool {
	return &funcTool{
		name:        "write",
		description: "Write a UTF-8 text file rooted at the workdir, creating parent directories as needed.",
		schema: objectSchema(map[string]any{
			"file_path": prop("string", "Path of the file to write, rooted at the workdir (absolute paths inside it are allowed)."),
			"content":   prop("string", "Full file contents to write."),
		}, "file_path", "content"),
		env: env,
		run: textTool(execWrite),
	}
}

// BetaEditTool returns an anthropic.BetaTool that performs unique-match string
// replacement in a file under env.Workdir or an allowed root.
func BetaEditTool(env *AgentToolContext) anthropic.BetaTool {
	return &funcTool{
		name:        "edit",
		description: "Replace a unique occurrence of old_string with new_string in a file (set replace_all to replace every occurrence).",
		schema: objectSchema(map[string]any{
			"file_path":   prop("string", "Path of the file to edit, rooted at the workdir (absolute paths inside it are allowed)."),
			"old_string":  prop("string", "Substring to find and replace."),
			"new_string":  prop("string", "Replacement text."),
			"replace_all": prop("boolean", "Replace every occurrence instead of requiring a unique match."),
		}, "file_path", "old_string", "new_string"),
		env: env,
		run: textTool(execEdit),
	}
}

func execRead(_ context.Context, raw json.RawMessage, env *AgentToolContext) ([]anthropic.BetaToolResultBlockParamContentUnion, error) {
	var in anthropic.BetaManagedAgentsAgentToolset20260401ReadInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, toolErrorf("invalid read input: %v", err)
	}
	if in.FilePath == "" {
		return nil, toolErrorf("read: file_path is required")
	}
	root, rel, err := locateReadable(env, in.FilePath)
	if err != nil {
		return nil, toolErrorf("read: %v", err)
	}
	if len(in.ViewRange) != 0 && len(in.ViewRange) != 2 {
		return nil, toolErrorf("read: view_range must be [start_line, end_line]")
	}
	var content []anthropic.BetaToolResultBlockParamContentUnion
	found, err := root.ReadStream(rel, func(file securefs.File) (err error) {
		content, err = readMedia(file, in, env)
		if content == nil && err == nil {
			content, err = readText(file, in, env)
		}
		return err
	})
	if err == nil && !found {
		err = &securefs.Error{Code: securefs.NotFound, Path: rel}
	}
	var refusal *ToolError
	if err != nil && !errors.As(err, &refusal) {
		err = toolErrorf("read: %v", err)
	}
	return content, err
}

// readMedia returns an image or PDF as a base64 content block, or nil for any
// other file. It goes by the content as well as the name, because the API
// refuses a request that holds a block whose data is not of its media type.
func readMedia(file securefs.File, in anthropic.BetaManagedAgentsAgentToolset20260401ReadInput, env *AgentToolContext) ([]anthropic.BetaToolResultBlockParamContentUnion, error) {
	switch strings.ToLower(filepath.Ext(in.FilePath)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".pdf":
	default:
		return nil, nil
	}
	head, err := readHead(file)
	if err != nil {
		return nil, err
	}
	mediaType := http.DetectContentType(head)
	var limit int64
	switch mediaType {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		// n raw bytes encode to 4*ceil(n/3) base64 bytes.
		limit = maxBytes(env.MaxImageBase64Bytes, defaultMaxImageBase64Bytes) / 4 * 3
	case "application/pdf":
		limit = maxBytes(env.MaxPDFBytes, defaultMaxPDFBytes)
	default:
		return nil, nil
	}
	if len(in.ViewRange) != 0 {
		return nil, toolErrorf("read: view_range is not supported for image/PDF files")
	}
	if env.MaxFileBytes > 0 {
		limit = min(limit, env.MaxFileBytes)
	}
	data, size, err := readAtMost(file, limit)
	if err != nil {
		return nil, err
	}
	if size > limit {
		return nil, toolErrorf("read: %s is %d bytes, exceeds %d-byte limit for image/PDF files.", in.FilePath, size, limit)
	}
	encoded := base64.StdEncoding.EncodeToString(data)
	if mediaType == "application/pdf" {
		doc := &anthropic.BetaRequestDocumentBlockParam{}
		doc.Source.OfBase64 = &anthropic.BetaBase64PDFSourceParam{Data: encoded}
		return []anthropic.BetaToolResultBlockParamContentUnion{{OfDocument: doc}}, nil
	}
	img := &anthropic.BetaImageBlockParam{}
	img.Source.OfBase64 = &anthropic.BetaBase64ImageSourceParam{Data: encoded, MediaType: anthropic.BetaBase64ImageSourceMediaType(mediaType)}
	return []anthropic.BetaToolResultBlockParamContentUnion{{OfImage: img}}, nil
}

func readText(file securefs.File, in anthropic.BetaManagedAgentsAgentToolset20260401ReadInput, env *AgentToolContext) ([]anthropic.BetaToolResultBlockParamContentUnion, error) {
	limit := maxBytes(env.MaxFileBytes, defaultMaxReadBytes)
	var data []byte
	var err error
	if len(in.ViewRange) != 0 {
		data, err = readRange(file, in.FilePath, in.ViewRange[0], in.ViewRange[1], limit)
	} else {
		var size int64
		data, size, err = readAtMost(file, limit)
		if size > limit {
			return nil, toolErrorf("read: %s is %d bytes, exceeds %d-byte limit. Use the view_range parameter to read specific line ranges, e.g. view_range: [1, 500].",
				in.FilePath, size, limit)
		}
	}
	if err != nil {
		return nil, err
	}
	// JSON encoding would replace invalid bytes with U+FFFD.
	if !utf8.Valid(data) {
		return nil, toolErrorf("read: %s: not valid UTF-8 text, and not a PNG, JPEG, GIF, WebP or PDF file with its usual extension. The view_range parameter can still read lines that are valid UTF-8.", in.FilePath)
	}
	return textResult(string(data)), nil
}

// readHead returns the bytes that tell what kind of file it is.
func readHead(file securefs.File) ([]byte, error) {
	head := make([]byte, 512)
	n, err := file.ReadAt(head, 0)
	if err == io.EOF {
		err = nil
	}
	return head[:n], err
}

// readAtMost reads the whole file, unless size is over the limit.
func readAtMost(file securefs.File, limit int64) (data []byte, size int64, err error) {
	if file.Size() > limit {
		return nil, file.Size(), nil
	}
	// A file under /proc holds more than the size it reports.
	data, err = io.ReadAll(io.LimitReader(file, limit+1))
	return data, int64(len(data)), err
}

// readRange returns lines [startLine, endLine], capping the selected bytes at limit.
func readRange(file io.Reader, filePath string, startLine, endLine, limit int64) ([]byte, error) {
	lines := newLineRangeCollector(filePath, startLine, endLine, limit)
	// Raw byte chunks rather than bufio.Scanner or ReadString: a single huge
	// line must never be buffered whole, so memory stays bounded by limit plus
	// one chunk.
	chunk := make([]byte, readChunkBytes)
	for !lines.rangeIsEmpty() && !lines.rangeIsCollected() {
		n, readErr := file.Read(chunk)
		if err := lines.collectFrom(chunk[:n]); err != nil {
			return nil, err
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, readErr
		}
	}
	return lines.collected, nil
}

// lineRangeCollector collects the bytes of lines [startLine, endLine] from
// consecutive file chunks, capped at limit.
type lineRangeCollector struct {
	filePath           string
	startLine, endLine int64
	start, end         int
	limit              int64
	line               int
	collected          []byte
}

func newLineRangeCollector(filePath string, startLine, endLine, limit int64) *lineRangeCollector {
	end := math.MaxInt
	if endLine > 0 {
		end = int(endLine)
	}
	return &lineRangeCollector{
		filePath:  filePath,
		startLine: startLine,
		endLine:   endLine,
		start:     max(0, int(startLine)-1),
		end:       end,
		limit:     limit,
	}
}

func (c *lineRangeCollector) rangeIsEmpty() bool {
	return c.end <= c.start
}

func (c *lineRangeCollector) rangeIsCollected() bool {
	return c.line >= c.end
}

func (c *lineRangeCollector) collectFrom(chunk []byte) error {
	lineStart := 0
	for lineStart < len(chunk) && !c.rangeIsCollected() {
		newline := bytes.IndexByte(chunk[lineStart:], '\n')
		lineEnd := len(chunk)
		if newline >= 0 {
			newline += lineStart
			lineEnd = newline
		}
		if c.line >= c.start {
			if err := c.collect(chunk[lineStart:lineEnd], newline >= 0); err != nil {
				return err
			}
		}
		if newline < 0 {
			break
		}
		c.line++
		lineStart = newline + 1
	}
	return nil
}

func (c *lineRangeCollector) collect(lineBytes []byte, newlineTerminated bool) error {
	c.collected = append(c.collected, lineBytes...)
	if newlineTerminated && c.line+1 < c.end {
		c.collected = append(c.collected, '\n')
	}
	if int64(len(c.collected)) > c.limit {
		return c.overLimitError()
	}
	return nil
}

func (c *lineRangeCollector) overLimitError() error {
	if c.end-c.start == 1 {
		return &ToolError{Content: fmt.Sprintf("read: line %d of %s alone exceeds %d-byte limit. The read tool cannot return part of a line, so view_range cannot narrow this further.",
			c.start+1, c.filePath, c.limit)}
	}
	return &ToolError{Content: fmt.Sprintf("read: view_range [%d, %d] of %s exceeds %d-byte limit. Narrow the view_range to read a smaller portion.",
		c.startLine, c.endLine, c.filePath, c.limit)}
}

func execWrite(ctx context.Context, raw json.RawMessage, env *AgentToolContext) (string, bool) {
	var in anthropic.BetaManagedAgentsAgentToolset20260401WriteInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return errorf("invalid write input: %v", err)
	}
	if in.FilePath == "" {
		return errorf("write: file_path is required")
	}
	workdir, err := securefs.Trust(env.Workdir)
	if err == nil {
		_, err = securefs.EnsureRootAt(workdir, securefs.KeepPermissions)
	}
	if err == nil {
		err = writeText(ctx, env, in.FilePath, in.Content, nil)
	}
	if err != nil {
		return errorf("write: %v", err)
	}
	return fmt.Sprintf("wrote %d bytes to %s", len(in.Content), in.FilePath), false
}

func execEdit(ctx context.Context, raw json.RawMessage, env *AgentToolContext) (string, bool) {
	var in anthropic.BetaManagedAgentsAgentToolset20260401EditInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return errorf("invalid edit input: %v", err)
	}
	if in.FilePath == "" {
		return errorf("edit: file_path is required")
	}
	if in.OldString == "" {
		return errorf("edit: old_string is required")
	}
	root, rel, err := locate(env, in.FilePath)
	if err != nil {
		return errorf("edit: %v", err)
	}
	limit := maxBytes(env.MaxFileBytes, defaultMaxFileBytes)
	data, found, err := root.Read(rel, securefs.AtMost(limit))
	if errors.Is(err, securefs.TooLarge) {
		return errorf("edit: %s exceeds %d-byte limit. The edit tool loads the whole file and cannot modify a file this large.",
			in.FilePath, limit)
	}
	if err == nil && !found {
		err = &securefs.Error{Code: securefs.NotFound, Path: rel}
	}
	if err != nil {
		return errorf("edit: %v", err)
	}
	content := string(data)

	count := strings.Count(content, in.OldString)
	if count == 0 {
		return errorf("edit: old_string not found in %s", in.FilePath)
	}
	var updated string
	if in.ReplaceAll {
		size := int64(len(content)) + int64(count)*int64(len(in.NewString)-len(in.OldString))
		if count > 1 && size > limit {
			return errorf("edit: %d replacements would make %s %d bytes, exceeds %d-byte limit.",
				count, in.FilePath, size, limit)
		}
		updated = strings.ReplaceAll(content, in.OldString, in.NewString)
	} else {
		if count > 1 {
			return errorf("edit: old_string appears %d times in %s (must be unique)", count, in.FilePath)
		}
		// Count skips overlapping matches, such as "aba" at both ends of "ababa".
		first := strings.Index(content, in.OldString)
		if strings.Contains(content[first+1:], in.OldString) {
			return errorf("edit: old_string has overlapping matches in %s (must be unique)", in.FilePath)
		}
		updated = content[:first] + in.NewString + content[first+len(in.OldString):]
	}
	if err := writeText(ctx, env, in.FilePath, updated, &content); err != nil {
		return errorf("edit: %v", err)
	}
	return fmt.Sprintf("edited %s (%d replacement(s))", in.FilePath, count), false
}

func writeText(ctx context.Context, env *AgentToolContext, filePath, text string, replacing *string) error {
	root, rel, err := locate(env, filePath)
	if err != nil {
		return err
	}
	readOnly, err := trusted(slices.Concat(env.ReadOnlyRoots, savedOutputDirsOf(env)))
	if err != nil {
		return err
	}
	if lease, ok := worklease.FromContext(ctx); ok {
		real, err := realPath(env, filePath)
		if err != nil {
			return err
		}
		isReadOnly, err := securefs.InsideAny(readOnly)
		if err != nil {
			return err
		}
		if !isReadOnly(real) {
			isMemory, err := lease.WriteMemoryFile(ctx, real, text, replacing)
			if err != nil {
				return fmt.Errorf("%s: %w", filePath, err)
			}
			if isMemory {
				return nil
			}
		}
	}
	return root.WithReadOnly(readOnly).Write(rel, securefs.Bytes([]byte(text)), securefs.ReplaceExisting)
}
