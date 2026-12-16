package agenttoolset

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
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

// readChunkBytes is how much readRangeStreaming reads from the file at a time.
const readChunkBytes = 64 * 1024

// resolveMaxBytes turns a configured cap into an effective size limit. Zero
// selects def (the built-in default); a negative value disables the size check
// entirely (capped == false). It governs only the size guard — callers still
// reject non-regular files, since the FIFO/device hang hazard is unrelated to
// memory headroom.
func resolveMaxBytes(configured, def int64) (limit int64, capped bool) {
	switch {
	case configured < 0:
		return 0, false
	case configured == 0:
		return def, true
	default:
		return configured, true
	}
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
	path, err := resolveReadablePath(env, in.FilePath)
	if err != nil {
		return nil, toolErrorf("read: %v", err)
	}
	if len(in.ViewRange) != 0 && len(in.ViewRange) != 2 {
		return nil, toolErrorf("read: view_range must be [start_line, end_line]")
	}
	// Stat before any open: the size cap stops a multi-GB file from OOM'ing
	// the runner, and the mode check rejects FIFOs/devices/dirs before
	// open() can block on them.
	info, err := os.Stat(path)
	if err != nil {
		return nil, toolErrorf("read %s: %s", in.FilePath, fsErrorMessage(err))
	}
	if !info.Mode().IsRegular() {
		return nil, toolErrorf("read: %s is not a regular file", in.FilePath)
	}
	if media, err := readMedia(path, info, in, env); media != nil || err != nil {
		return media, err
	}
	text, isErr := readText(path, info, in, env)
	// JSON encoding would replace invalid bytes with U+FFFD.
	if !isErr && !utf8.ValidString(text) {
		return nil, toolErrorf("read: %s: not valid UTF-8 text, and not a PNG, JPEG, GIF, WebP or PDF file with its usual extension. The view_range parameter can still read lines that are valid UTF-8.", in.FilePath)
	}
	return textOrError(text, isErr)
}

// readMedia returns the image or PDF at path as a base64 content block, or nil
// for any other file. It goes by the content as well as the name, because the
// API refuses a request that holds a block whose data is not of its media type.
func readMedia(path string, info os.FileInfo, in anthropic.BetaManagedAgentsAgentToolset20260401ReadInput, env *AgentToolContext) ([]anthropic.BetaToolResultBlockParamContentUnion, error) {
	switch strings.ToLower(filepath.Ext(in.FilePath)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".pdf":
	default:
		return nil, nil
	}
	mediaType, err := sniffMediaType(path)
	if err != nil {
		return nil, toolErrorf("read %s: %s", in.FilePath, fsErrorMessage(err))
	}
	var limit int64
	var capped bool
	switch mediaType {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		limit, capped = resolveMaxBytes(env.MaxImageBase64Bytes, defaultMaxImageBase64Bytes)
		// n raw bytes encode to 4*ceil(n/3) base64 bytes.
		limit = limit / 4 * 3
	case "application/pdf":
		limit, capped = resolveMaxBytes(env.MaxPDFBytes, defaultMaxPDFBytes)
	default:
		return nil, nil
	}
	if len(in.ViewRange) != 0 {
		return nil, toolErrorf("read: view_range is not supported for image/PDF files")
	}
	if env.MaxFileBytes > 0 && (!capped || env.MaxFileBytes < limit) {
		limit, capped = env.MaxFileBytes, true
	}
	if capped && info.Size() > limit {
		return nil, toolErrorf("read: %s is %d bytes, exceeds %d-byte limit for image/PDF files.", in.FilePath, info.Size(), limit)
	}
	data, over, err := readFileAtMost(path, info.Size(), limit, capped)
	if err != nil {
		return nil, toolErrorf("read %s: %s", in.FilePath, fsErrorMessage(err))
	}
	if over {
		return nil, toolErrorf("read: %s holds more than the %d-byte limit for image/PDF files.", in.FilePath, limit)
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

func sniffMediaType(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	head, err := io.ReadAll(io.LimitReader(f, 512))
	return http.DetectContentType(head), err
}

func readText(path string, info os.FileInfo, in anthropic.BetaManagedAgentsAgentToolset20260401ReadInput, env *AgentToolContext) (string, bool) {
	limit, capped := resolveMaxBytes(env.MaxFileBytes, defaultMaxReadBytes)
	if capped && info.Size() > limit {
		if len(in.ViewRange) == 0 {
			return errorf("read: %s is %d bytes, exceeds %d-byte limit. Use the view_range parameter to read specific line ranges, e.g. view_range: [1, 500].",
				in.FilePath, info.Size(), limit)
		}
		return readRangeStreaming(path, in.FilePath, in.ViewRange[0], in.ViewRange[1], limit)
	}
	data, over, err := readFileAtMost(path, info.Size(), limit, capped)
	if err != nil {
		return errorf("read %s: %s", in.FilePath, fsErrorMessage(err))
	}
	if over {
		if len(in.ViewRange) == 0 {
			return errorf("read: %s holds more than the %d-byte limit. Use the view_range parameter to read specific line ranges, e.g. view_range: [1, 500].",
				in.FilePath, limit)
		}
		return readRangeStreaming(path, in.FilePath, in.ViewRange[0], in.ViewRange[1], limit)
	}
	if len(in.ViewRange) == 0 {
		return string(data), false
	}
	lines := strings.Split(string(data), "\n")
	start := max(0, int(in.ViewRange[0])-1)
	if start >= len(lines) {
		return "", false
	}
	end := len(lines)
	if endLine := int(in.ViewRange[1]); endLine > 0 && endLine < end {
		end = endLine
	}
	// An inverted range selects nothing; without this lines[start:end] panics.
	if end < start {
		return "", false
	}
	return strings.Join(lines[start:end], "\n"), false
}

// readRangeStreaming returns lines [startLine, endLine] of the file at path,
// capping the selected bytes at limit.
func readRangeStreaming(path, filePath string, startLine, endLine, limit int64) (string, bool) {
	lines := newLineRangeCollector(filePath, startLine, endLine, limit)
	if lines.rangeIsEmpty() {
		return "", false
	}
	f, err := os.Open(path)
	if err != nil {
		return errorf("read %s: %s", filePath, fsErrorMessage(err))
	}
	defer f.Close()
	// Raw byte chunks rather than bufio.Scanner or ReadString: a single huge
	// line must never be buffered whole, so memory stays bounded by limit plus
	// one chunk.
	chunk := make([]byte, readChunkBytes)
	for {
		n, readErr := f.Read(chunk)
		if err := lines.collectFrom(chunk[:n]); err != nil {
			return err.Error(), true
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return errorf("read %s: %s", filePath, fsErrorMessage(readErr))
		}
		if lines.rangeIsCollected() {
			break
		}
	}
	return lines.text(), false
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

func (c *lineRangeCollector) text() string {
	return string(c.collected)
}

func execWrite(ctx context.Context, raw json.RawMessage, env *AgentToolContext) (string, bool) {
	var in anthropic.BetaManagedAgentsAgentToolset20260401WriteInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return errorf("invalid write input: %v", err)
	}
	if in.FilePath == "" {
		return errorf("write: file_path is required")
	}
	path, err := resolveWritablePath(env, in.FilePath)
	if err != nil {
		return errorf("write: %v", err)
	}
	if err := writeText(ctx, "write", in.FilePath, path, in.Content, nil); err != nil {
		return err.Error(), true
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
	path, err := resolveWritablePath(env, in.FilePath)
	if err != nil {
		return errorf("edit: %v", err)
	}
	// Stat before any open: the size cap stops a multi-GB file from OOM'ing
	// the runner, and the mode check rejects FIFOs/devices/dirs before
	// open() can block on them.
	info, err := os.Stat(path)
	if err != nil {
		return errorf("edit %s: %s", in.FilePath, fsErrorMessage(err))
	}
	if !info.Mode().IsRegular() {
		return errorf("edit: %s is not a regular file", in.FilePath)
	}
	limit, capped := resolveMaxBytes(env.MaxFileBytes, defaultMaxFileBytes)
	if capped && info.Size() > limit {
		return errorf("edit: %s is %d bytes, exceeds %d-byte limit. The edit tool loads the whole file and cannot modify a file this large.",
			in.FilePath, info.Size(), limit)
	}
	data, over, err := readFileAtMost(path, info.Size(), limit, capped)
	if err != nil {
		return errorf("edit %s: %s", in.FilePath, fsErrorMessage(err))
	}
	if over {
		return errorf("edit: %s holds more than the %d-byte limit. The edit tool loads the whole file and cannot modify a file this large.",
			in.FilePath, limit)
	}
	content := string(data)

	count := strings.Count(content, in.OldString)
	if count == 0 {
		return errorf("edit: old_string not found in %s", in.FilePath)
	}
	var updated string
	if in.ReplaceAll {
		size := int64(len(content)) + int64(count)*int64(len(in.NewString)-len(in.OldString))
		if capped && count > 1 && size > limit {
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
	if err := writeText(ctx, "edit", in.FilePath, path, updated, &content); err != nil {
		return err.Error(), true
	}
	return fmt.Sprintf("edited %s (%d replacement(s))", in.FilePath, count), false
}

func writeText(ctx context.Context, op, filePath, path, text string, replacing *string) error {
	if lease, ok := worklease.FromContext(ctx); ok {
		isMemory, err := lease.WriteMemoryFile(ctx, path, text, replacing)
		switch {
		case errors.As(err, new(*fs.PathError)):
			return fmt.Errorf("%s %s: %s", op, filePath, fsErrorMessage(err))
		case err != nil:
			return fmt.Errorf("%s: %s: %w", op, filePath, err)
		case isMemory:
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("%s %s: mkdir: %s", op, filePath, fsErrorMessage(err))
	}
	if err := atomicWriteFile(path, []byte(text)); err != nil {
		return fmt.Errorf("%s %s: %s", op, filePath, fsErrorMessage(err))
	}
	return nil
}

// atomicWriteFile writes data to a temp file in the destination directory and
// renames it over path, so a concurrent reader never observes a half-written
// file and a failed write leaves the original intact. The write/edit file tools
// go through this; rename is atomic only within a single filesystem, which
// holds here because the temp file is created alongside the destination.
func atomicWriteFile(path string, data []byte) error {
	perm := os.FileMode(0o600)
	if info, err := os.Stat(path); err == nil {
		perm = info.Mode().Perm()
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".agenttoolset-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		// Best-effort cleanup if we bail before the rename succeeds.
		_ = os.Remove(tmpName)
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// readFileAtMost is os.ReadFile, through readAtMost when capped.
func readFileAtMost(path string, size, limit int64, capped bool) (data []byte, over bool, err error) {
	if !capped {
		data, err = os.ReadFile(path)
		return data, false, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	return readAtMost(f, size, limit)
}

// readAtMost reads r to its end, or reports over once r has yielded more than
// limit bytes: a file under /proc holds more than the size it reports, which
// only sizes the buffer here.
func readAtMost(r io.Reader, size, limit int64) (data []byte, over bool, err error) {
	buf := bytes.NewBuffer(make([]byte, 0, min(size, limit)+bytes.MinRead))
	_, err = buf.ReadFrom(io.LimitReader(r, limit+1))
	return buf.Bytes(), int64(buf.Len()) > limit, err
}
