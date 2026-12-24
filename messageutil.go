package anthropic

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/apijson"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/paramutil"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
)

// Accumulate builds up the Message incrementally from a MessageStreamEvent. The Message then can be used as
// any other Message, including the Message.JSON field, which holds the wire JSON with the streamed deltas
// applied and is complete once message_stop arrives.
//
//	message := anthropic.Message{}
//	for stream.Next() {
//		event := stream.Current()
//		message.Accumulate(event)
//	}
func (acc *Message) Accumulate(event MessageStreamEventUnion) error {
	if acc == nil {
		return fmt.Errorf("accumulate: cannot accumulate into nil Message")
	}

	switch event.Type {
	case "message_start":
		*acc = event.Message
	case "message_delta":
		// stop_reason, stop_sequence and stop_details are always sent and null is
		// their final value when the turn carries no such detail.
		acc.StopReason = event.Delta.StopReason
		acc.StopSequence = event.Delta.StopSequence
		acc.StopDetails = event.Delta.StopDetails
		if event.Delta.JSON.Container.Valid() {
			acc.Container = event.Delta.Container
		}
		// Every usage count here is a cumulative whole-message total, so it
		// overwrites rather than adds; the ones that do not apply are omitted, and
		// message_start keeps the last word on those.
		acc.Usage.OutputTokens = event.Usage.OutputTokens
		if event.Usage.JSON.InputTokens.Valid() {
			acc.Usage.InputTokens = event.Usage.InputTokens
		}
		if event.Usage.JSON.CacheCreationInputTokens.Valid() {
			acc.Usage.CacheCreationInputTokens = event.Usage.CacheCreationInputTokens
		}
		if event.Usage.JSON.CacheReadInputTokens.Valid() {
			acc.Usage.CacheReadInputTokens = event.Usage.CacheReadInputTokens
		}
		if event.Usage.JSON.ServerToolUse.Valid() {
			acc.Usage.ServerToolUse = event.Usage.ServerToolUse
		}
		if event.Usage.JSON.OutputTokensDetails.Valid() {
			acc.Usage.OutputTokensDetails = event.Usage.OutputTokensDetails
		}
		acc.JSON.raw = mergeRaw(acc.JSON.raw, "", event.Delta.JSON.raw)
		acc.JSON.raw = mergeRaw(acc.JSON.raw, "usage", event.Usage.RawJSON())
	case "content_block_start":
		// Content blocks start in index order with no gaps: a start event always
		// addresses the slot right after the previous block, even when deltas and
		// stops for still-open blocks interleave after it.
		if event.Index != int64(len(acc.Content)) {
			return fmt.Errorf("received event of type %s for content block at index %d, expected index %d", event.Type, event.Index, len(acc.Content))
		}
		acc.Content = append(acc.Content, ContentBlockUnion{})
		err := acc.Content[event.Index].UnmarshalJSON([]byte(event.ContentBlock.RawJSON()))
		if err != nil {
			return err
		}
	case "content_block_delta":
		if err := checkContentBlockIndex(event.Type, event.Index, len(acc.Content)); err != nil {
			return err
		}
		cb := &acc.Content[event.Index]
		switch event.Delta.Type {
		case "text_delta":
			acc.deltas.append(event.Index, &cb.Text, event.Delta.Text)
		case "input_json_delta":
			if len(event.Delta.PartialJSON) != 0 {
				if string(cb.Input) == "{}" {
					cb.Input = []byte(event.Delta.PartialJSON)
				} else {
					cb.Input = append(cb.Input, event.Delta.PartialJSON...)
				}
			}
		case "thinking_delta":
			acc.deltas.append(event.Index, &cb.Thinking, event.Delta.Thinking)
		case "signature_delta":
			cb.Signature += event.Delta.Signature
		case "citations_delta":
			citation := TextCitationUnion{}
			err := citation.UnmarshalJSON([]byte(event.Delta.Citation.RawJSON()))
			if err != nil {
				return fmt.Errorf("could not unmarshal citation delta into citation type: %w", err)
			}
			cb.Citations = append(cb.Citations, citation)
		}
	case "message_stop":
		// A block whose stop event never arrived has not been refreshed yet.
		for i := range acc.Content {
			refreshContentBlockRaw(&acc.Content[i])
		}
		acc.JSON.raw, _ = sjson.SetRaw(acc.JSON.raw, "content", rawArray(acc.Content))
		acc.deltas = deltaBuffers{}
	case "content_block_stop":
		if err := checkContentBlockIndex(event.Type, event.Index, len(acc.Content)); err != nil {
			return err
		}
		refreshContentBlockRaw(&acc.Content[event.Index])
	}

	return nil
}

// deltaBuffers appends streamed text to string fields in amortized constant
// time. It has one builder per content block. The zero value is ready to use.
type deltaBuffers struct {
	// self tells a copy from the original: a copy must not write to its builders.
	self     *deltaBuffers
	builders []*strings.Builder
}

// append sets *dst to *dst + delta. While *dst is what the last append left
// there, the two strings share memory and comparing them compares pointers. A
// value that the caller has assigned since then is copied once.
func (d *deltaBuffers) append(index int64, dst *string, delta string) {
	if d.self != d {
		*d = deltaBuffers{self: d}
	}
	for int64(len(d.builders)) <= index {
		d.builders = append(d.builders, &strings.Builder{})
	}
	b := d.builders[index]
	if *dst != b.String() {
		b.Reset()
		b.WriteString(*dst)
	}
	b.WriteString(delta)
	*dst = b.String()
}

// refreshContentBlockRaw overlays the delta-mutated fields onto the block's
// wire JSON, leaving a block that received no deltas byte for byte.
func refreshContentBlockRaw(cb *ContentBlockUnion) {
	raw := cb.JSON.raw
	if cb.Text != "" {
		raw, _ = sjson.SetRaw(raw, "text", jsonString(cb.Text))
	}
	if cb.Thinking != "" {
		raw, _ = sjson.SetRaw(raw, "thinking", jsonString(cb.Thinking))
	}
	if cb.Signature != "" {
		raw, _ = sjson.SetRaw(raw, "signature", jsonString(cb.Signature))
	}
	if json.Valid(cb.Input) {
		raw, _ = sjson.SetRaw(raw, "input", string(cb.Input))
	} else if len(cb.Input) > 0 {
		// A cut-off tool call left non-JSON input; empty it so the block marshals.
		cb.Input = json.RawMessage(`{}`)
	}
	if len(cb.Citations) > 0 {
		raw, _ = sjson.SetRaw(raw, "citations", rawArray(cb.Citations))
	}
	cb.JSON.raw = raw
}

// jsonString encodes s as the server does, leaving <, > and & literal, which
// sjson.Set does inconsistently.
func jsonString(s string) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(s)
	return strings.TrimSuffix(b.String(), "\n")
}

// mergeRaw merges the wire object src into dst at path, skipping the nulls
// message_delta sends for values it is not updating.
func mergeRaw(dst, path, src string) string {
	if path != "" {
		path += "."
	}
	gjson.Parse(src).ForEach(func(key, value gjson.Result) bool {
		if value.Type == gjson.Null {
			return true
		}
		dst, _ = sjson.SetRaw(dst, path+apijson.EscapeSJSONKey(key.String()), value.Raw)
		return true
	})
	return dst
}

// rawArray renders the wire JSON of each item as an array, skipping any item
// with none, such as a block whose start event carried no content_block.
func rawArray[T interface{ RawJSON() string }](items []T) string {
	raws := make([]string, 0, len(items))
	for _, item := range items {
		if raw := item.RawJSON(); raw != "" {
			raws = append(raws, raw)
		}
	}
	return "[" + strings.Join(raws, ",") + "]"
}

// checkContentBlockIndex reports an error if a stream event's index does not
// address one of the numBlocks content blocks accumulated so far. Delta and
// stop events may interleave across open content blocks, so they address
// blocks by index rather than applying to the most recently started block.
func checkContentBlockIndex(eventType string, index int64, numBlocks int) error {
	if index < 0 || index >= int64(numBlocks) {
		return fmt.Errorf("received event of type %s for content block at index %d but there are only %d content blocks", eventType, index, numBlocks)
	}
	return nil
}

// ToParam converters

func (r Message) ToParam() MessageParam {
	var p AssistantMessageParam
	p.Role = r.Role
	p.Content = make([]ContentBlockParamUnion, len(r.Content))
	for i, c := range r.Content {
		p.Content[i] = c.ToParam()
	}
	return MessageParam{OfAssistant: &p}
}

// ToParam converts the block into the param that sends it back in a later
// request. A block or citation of a type this SDK version does not model has no
// Of* variant, so it is sent as its raw JSON with every Of* field nil; after
// [Message.Accumulate] that raw JSON lacks any deltas of an unmodeled type.
func (r ContentBlockUnion) ToParam() ContentBlockParamUnion {
	variant := r.AsAny()
	if variant == nil {
		return param.Override[ContentBlockParamUnion](json.RawMessage(r.RawJSON()))
	}
	return variant.toParamUnion()
}

func (variant TextBlock) toParamUnion() ContentBlockParamUnion {
	p := variant.ToParam()
	return ContentBlockParamUnion{OfText: &p}
}

func (variant ToolUseBlock) toParamUnion() ContentBlockParamUnion {
	p := variant.ToParam()
	return ContentBlockParamUnion{OfToolUse: &p}
}

func (variant WebSearchToolResultBlock) toParamUnion() ContentBlockParamUnion {
	p := variant.ToParam()
	return ContentBlockParamUnion{OfWebSearchToolResult: &p}
}

func (variant ServerToolUseBlock) toParamUnion() ContentBlockParamUnion {
	p := variant.ToParam()
	return ContentBlockParamUnion{OfServerToolUse: &p}
}

func (variant ThinkingBlock) toParamUnion() ContentBlockParamUnion {
	p := variant.ToParam()
	return ContentBlockParamUnion{OfThinking: &p}
}

func (variant RedactedThinkingBlock) toParamUnion() ContentBlockParamUnion {
	p := variant.ToParam()
	return ContentBlockParamUnion{OfRedactedThinking: &p}
}

func (r RedactedThinkingBlock) ToParam() RedactedThinkingBlockParam {
	var p RedactedThinkingBlockParam
	p.Type = r.Type
	p.Data = r.Data
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r ToolUseBlock) ToParam() ToolUseBlockParam {
	var toolUse ToolUseBlockParam
	toolUse.Type = r.Type
	toolUse.ID = r.ID
	toolUse.Input = r.Input
	toolUse.Name = r.Name
	toolUse.ToolsetName = paramutil.ToOpt(r.ToolsetName, r.JSON.ToolsetName)
	if r.JSON.Caller.Valid() {
		toolUse.Caller = r.Caller.toParam()
	}
	setExtraFields(&toolUse, r.JSON.ExtraFields)
	return toolUse
}

// toParam converts a caller. The other three caller unions share this layout
// and convert through it.
func (r ToolUseBlockCallerUnion) toParam() ToolUseBlockParamCallerUnion {
	var p ToolUseBlockParamCallerUnion
	switch v := r.AsAny().(type) {
	case DirectCaller:
		c := v.ToParam()
		p.OfDirect = &c
	case ServerToolCaller:
		c := v.ToParam()
		p.OfCodeExecution20250825 = &c
	case ServerToolCaller20260120:
		c := v.ToParam()
		p.OfCodeExecution20260120 = &c
	default:
		p = param.Override[ToolUseBlockParamCallerUnion](json.RawMessage(r.RawJSON()))
	}
	return p
}

func (r ServerToolUseBlockCallerUnion) toParam() ServerToolUseBlockParamCallerUnion {
	return ServerToolUseBlockParamCallerUnion(ToolUseBlockCallerUnion(r).toParam())
}

func (r WebSearchToolResultBlockCallerUnion) toParam() WebSearchToolResultBlockParamCallerUnion {
	return WebSearchToolResultBlockParamCallerUnion(ToolUseBlockCallerUnion(r).toParam())
}

func (r WebFetchToolResultBlockCallerUnion) toParam() WebFetchToolResultBlockParamCallerUnion {
	return WebFetchToolResultBlockParamCallerUnion(ToolUseBlockCallerUnion(r).toParam())
}

func (citationVariant CitationCharLocation) toParamUnion() TextCitationParamUnion {
	var citationParam CitationCharLocationParam
	citationParam.Type = citationVariant.Type
	citationParam.DocumentTitle = paramutil.ToOpt(citationVariant.DocumentTitle, citationVariant.JSON.DocumentTitle)
	citationParam.CitedText = citationVariant.CitedText
	citationParam.DocumentIndex = citationVariant.DocumentIndex
	citationParam.EndCharIndex = citationVariant.EndCharIndex
	citationParam.StartCharIndex = citationVariant.StartCharIndex
	setExtraFields(&citationParam, citationVariant.JSON.ExtraFields)
	return TextCitationParamUnion{OfCharLocation: &citationParam}
}

func (citationVariant CitationPageLocation) toParamUnion() TextCitationParamUnion {
	var citationParam CitationPageLocationParam
	citationParam.Type = citationVariant.Type
	citationParam.DocumentTitle = paramutil.ToOpt(citationVariant.DocumentTitle, citationVariant.JSON.DocumentTitle)
	citationParam.CitedText = citationVariant.CitedText
	citationParam.DocumentIndex = citationVariant.DocumentIndex
	citationParam.EndPageNumber = citationVariant.EndPageNumber
	citationParam.StartPageNumber = citationVariant.StartPageNumber
	setExtraFields(&citationParam, citationVariant.JSON.ExtraFields)
	return TextCitationParamUnion{OfPageLocation: &citationParam}
}

func (citationVariant CitationContentBlockLocation) toParamUnion() TextCitationParamUnion {
	var citationParam CitationContentBlockLocationParam
	citationParam.Type = citationVariant.Type
	citationParam.DocumentTitle = paramutil.ToOpt(citationVariant.DocumentTitle, citationVariant.JSON.DocumentTitle)
	citationParam.CitedText = citationVariant.CitedText
	citationParam.DocumentIndex = citationVariant.DocumentIndex
	citationParam.EndBlockIndex = citationVariant.EndBlockIndex
	citationParam.StartBlockIndex = citationVariant.StartBlockIndex
	setExtraFields(&citationParam, citationVariant.JSON.ExtraFields)
	return TextCitationParamUnion{OfContentBlockLocation: &citationParam}
}

func (citationVariant CitationsSearchResultLocation) toParamUnion() TextCitationParamUnion {
	var citationParam CitationSearchResultLocationParam
	citationParam.Type = citationVariant.Type
	citationParam.CitedText = citationVariant.CitedText
	citationParam.Title = paramutil.ToOpt(citationVariant.Title, citationVariant.JSON.Title)
	citationParam.EndBlockIndex = citationVariant.EndBlockIndex
	citationParam.SearchResultIndex = citationVariant.SearchResultIndex
	citationParam.Source = citationVariant.Source
	citationParam.StartBlockIndex = citationVariant.StartBlockIndex
	setExtraFields(&citationParam, citationVariant.JSON.ExtraFields)
	return TextCitationParamUnion{OfSearchResultLocation: &citationParam}
}

func (citationVariant CitationsWebSearchResultLocation) toParamUnion() TextCitationParamUnion {
	var citationParam CitationWebSearchResultLocationParam
	citationParam.Type = citationVariant.Type
	citationParam.CitedText = citationVariant.CitedText
	citationParam.Title = paramutil.ToOpt(citationVariant.Title, citationVariant.JSON.Title)
	citationParam.EncryptedIndex = citationVariant.EncryptedIndex
	citationParam.URL = citationVariant.URL
	setExtraFields(&citationParam, citationVariant.JSON.ExtraFields)
	return TextCitationParamUnion{OfWebSearchResultLocation: &citationParam}
}

func (r TextBlock) ToParam() TextBlockParam {
	var p TextBlockParam
	p.Type = r.Type
	p.Text = r.Text

	// Distinguish between a nil and zero length slice, since some compatible
	// APIs may not require citations.
	if r.Citations != nil {
		p.Citations = make([]TextCitationParamUnion, 0, len(r.Citations))
	}

	for _, citation := range r.Citations {
		p.Citations = append(p.Citations, citation.toParam())
	}

	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r TextCitationUnion) toParam() TextCitationParamUnion {
	variant := r.AsAny()
	if variant == nil {
		return param.Override[TextCitationParamUnion](json.RawMessage(r.RawJSON()))
	}
	return variant.toParamUnion()
}

func (r ThinkingBlock) ToParam() ThinkingBlockParam {
	var p ThinkingBlockParam
	p.Type = r.Type
	p.Signature = r.Signature
	p.Thinking = r.Thinking
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r ServerToolUseBlock) ToParam() ServerToolUseBlockParam {
	var p ServerToolUseBlockParam
	p.Type = r.Type
	p.ID = r.ID
	p.Input = r.Input
	p.Name = ServerToolUseBlockParamName(r.Name)
	if r.JSON.Caller.Valid() {
		p.Caller = r.Caller.toParam()
	}
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r WebSearchToolResultBlock) ToParam() WebSearchToolResultBlockParam {
	var p WebSearchToolResultBlockParam
	p.Type = r.Type
	p.ToolUseID = r.ToolUseID
	p.Content = r.Content.ToParam()
	if r.JSON.Caller.Valid() {
		p.Caller = r.Caller.toParam()
	}
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r WebSearchResultBlock) ToParam() WebSearchResultBlockParam {
	var p WebSearchResultBlockParam
	p.Type = r.Type
	p.EncryptedContent = r.EncryptedContent
	p.Title = r.Title
	p.URL = r.URL
	p.PageAge = paramutil.ToOpt(r.PageAge, r.JSON.PageAge)
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r WebSearchToolResultBlockContentUnion) ToParam() WebSearchToolResultBlockParamContentUnion {
	var p WebSearchToolResultBlockParamContentUnion

	if r.JSON.OfWebSearchResultBlockArray.Valid() {
		// content is required, so send [] rather than omitting it.
		p.OfWebSearchToolResultBlockItem = make([]WebSearchResultBlockParam, 0, len(r.OfWebSearchResultBlockArray))
		for _, block := range r.OfWebSearchResultBlockArray {
			p.OfWebSearchToolResultBlockItem = append(p.OfWebSearchToolResultBlockItem, block.ToParam())
		}
		return p
	}

	switch r.Type {
	case "web_search_tool_result_error", "":
		p.OfRequestWebSearchToolResultError = &WebSearchToolRequestErrorParam{
			ErrorCode: WebSearchToolResultErrorCode(r.ErrorCode),
		}
		setExtraFields(p.OfRequestWebSearchToolResultError, r.AsResponseWebSearchToolResultError().JSON.ExtraFields)
	default:
		p = param.Override[WebSearchToolResultBlockParamContentUnion](json.RawMessage(r.RawJSON()))
	}
	return p
}

func (variant WebFetchToolResultBlock) toParamUnion() ContentBlockParamUnion {
	p := variant.ToParam()
	return ContentBlockParamUnion{OfWebFetchToolResult: &p}
}

func (variant CodeExecutionToolResultBlock) toParamUnion() ContentBlockParamUnion {
	p := variant.ToParam()
	return ContentBlockParamUnion{OfCodeExecutionToolResult: &p}
}

func (variant BashCodeExecutionToolResultBlock) toParamUnion() ContentBlockParamUnion {
	p := variant.ToParam()
	return ContentBlockParamUnion{OfBashCodeExecutionToolResult: &p}
}

func (variant TextEditorCodeExecutionToolResultBlock) toParamUnion() ContentBlockParamUnion {
	p := variant.ToParam()
	return ContentBlockParamUnion{OfTextEditorCodeExecutionToolResult: &p}
}

func (variant ToolSearchToolResultBlock) toParamUnion() ContentBlockParamUnion {
	p := variant.ToParam()
	return ContentBlockParamUnion{OfToolSearchToolResult: &p}
}

func (variant ContainerUploadBlock) toParamUnion() ContentBlockParamUnion {
	p := variant.ToParam()
	return ContentBlockParamUnion{OfContainerUpload: &p}
}

func (r WebFetchToolResultBlock) ToParam() WebFetchToolResultBlockParam {
	var p WebFetchToolResultBlockParam
	p.Type = r.Type
	p.ToolUseID = r.ToolUseID
	if r.Content.Type == "web_fetch_tool_result_error" || isReloadedResult(r.Content.JSON.ErrorCode) {
		p.Content.OfRequestWebFetchToolResultError = &WebFetchToolResultErrorBlockParam{
			ErrorCode: r.Content.ErrorCode,
		}
		setExtraFields(p.Content.OfRequestWebFetchToolResultError, r.Content.AsResponseWebFetchToolResultError().JSON.ExtraFields)
	} else {
		p.Content = param.Override[WebFetchToolResultBlockParamContentUnion](json.RawMessage(r.Content.RawJSON()))
	}
	if r.JSON.Caller.Valid() {
		p.Caller = r.Caller.toParam()
	}
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r ContainerUploadBlock) ToParam() ContainerUploadBlockParam {
	var p ContainerUploadBlockParam
	p.Type = r.Type
	p.FileID = r.FileID
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r BashCodeExecutionToolResultBlock) ToParam() BashCodeExecutionToolResultBlockParam {
	var p BashCodeExecutionToolResultBlockParam
	p.Type = r.Type
	p.ToolUseID = r.ToolUseID

	switch {
	case r.Content.Type == "bash_code_execution_tool_result_error", isReloadedResult(r.Content.JSON.ErrorCode):
		p.Content.OfRequestBashCodeExecutionToolResultError = &BashCodeExecutionToolResultErrorParam{
			ErrorCode: BashCodeExecutionToolResultErrorCode(r.Content.ErrorCode),
		}
		setExtraFields(p.Content.OfRequestBashCodeExecutionToolResultError, r.Content.AsResponseBashCodeExecutionToolResultError().JSON.ExtraFields)
	case r.Content.Type == "bash_code_execution_result", r.Content.Type == "":
		requestBashContentResult := &BashCodeExecutionResultBlockParam{
			// content is required, so send [] rather than omitting it.
			Content:    make([]BashCodeExecutionOutputBlockParam, 0, len(r.Content.Content)),
			ReturnCode: r.Content.ReturnCode,
			Stderr:     r.Content.Stderr,
			Stdout:     r.Content.Stdout,
		}
		for _, block := range r.Content.Content {
			requestBashContentResult.Content = append(requestBashContentResult.Content, block.ToParam())
		}
		setExtraFields(requestBashContentResult, r.Content.AsResponseBashCodeExecutionResultBlock().JSON.ExtraFields)
		p.Content.OfRequestBashCodeExecutionResultBlock = requestBashContentResult
	default:
		p.Content = param.Override[BashCodeExecutionToolResultBlockParamContentUnion](json.RawMessage(r.Content.RawJSON()))
	}

	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r BashCodeExecutionOutputBlock) ToParam() BashCodeExecutionOutputBlockParam {
	var p BashCodeExecutionOutputBlockParam
	p.Type = r.Type
	p.FileID = r.FileID
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r CodeExecutionToolResultBlock) ToParam() CodeExecutionToolResultBlockParam {
	var p CodeExecutionToolResultBlockParam
	p.Type = r.Type
	p.ToolUseID = r.ToolUseID
	// content is required, so send [] rather than omitting it.
	files := make([]CodeExecutionOutputBlockParam, 0, len(r.Content.Content))
	for _, block := range r.Content.Content {
		files = append(files, block.ToParam())
	}
	switch {
	case r.Content.Type == "code_execution_tool_result_error", isReloadedResult(r.Content.JSON.ErrorCode):
		p.Content.OfRequestCodeExecutionToolResultError = &CodeExecutionToolResultErrorParam{
			ErrorCode: r.Content.ErrorCode,
		}
		setExtraFields(p.Content.OfRequestCodeExecutionToolResultError, r.Content.AsResponseCodeExecutionToolResultError().JSON.ExtraFields)
	case r.Content.Type == "encrypted_code_execution_result":
		p.Content.OfRequestEncryptedCodeExecutionResultBlock = &EncryptedCodeExecutionResultBlockParam{
			Content:         files,
			EncryptedStdout: r.Content.EncryptedStdout,
			ReturnCode:      r.Content.ReturnCode,
			Stderr:          r.Content.Stderr,
		}
		setExtraFields(p.Content.OfRequestEncryptedCodeExecutionResultBlock, r.Content.AsResponseEncryptedCodeExecutionResultBlock().JSON.ExtraFields)
	case r.Content.Type == "code_execution_result", r.Content.Type == "":
		p.Content.OfRequestCodeExecutionResultBlock = &CodeExecutionResultBlockParam{
			Content:    files,
			ReturnCode: r.Content.ReturnCode,
			Stderr:     r.Content.Stderr,
			Stdout:     r.Content.Stdout,
		}
		setExtraFields(p.Content.OfRequestCodeExecutionResultBlock, r.Content.AsResponseCodeExecutionResultBlock().JSON.ExtraFields)
	default:
		p.Content = param.Override[CodeExecutionToolResultBlockParamContentUnion](json.RawMessage(r.Content.RawJSON()))
	}
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r CodeExecutionOutputBlock) ToParam() CodeExecutionOutputBlockParam {
	var p CodeExecutionOutputBlockParam
	p.Type = r.Type
	p.FileID = r.FileID
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r TextEditorCodeExecutionToolResultBlock) ToParam() TextEditorCodeExecutionToolResultBlockParam {
	var p TextEditorCodeExecutionToolResultBlockParam
	p.Type = r.Type
	p.ToolUseID = r.ToolUseID
	if r.Content.Type == "text_editor_code_execution_tool_result_error" || isReloadedResult(r.Content.JSON.ErrorCode) {
		p.Content.OfRequestTextEditorCodeExecutionToolResultError = &TextEditorCodeExecutionToolResultErrorParam{
			ErrorCode:    TextEditorCodeExecutionToolResultErrorCode(r.Content.ErrorCode),
			ErrorMessage: paramutil.ToOpt(r.Content.ErrorMessage, r.Content.JSON.ErrorMessage),
		}
		setExtraFields(p.Content.OfRequestTextEditorCodeExecutionToolResultError, r.Content.AsResponseTextEditorCodeExecutionToolResultError().JSON.ExtraFields)
	} else {
		p.Content = param.Override[TextEditorCodeExecutionToolResultBlockParamContentUnion](json.RawMessage(r.Content.RawJSON()))
	}
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r ToolSearchToolResultBlock) ToParam() ToolSearchToolResultBlockParam {
	var p ToolSearchToolResultBlockParam
	p.Type = r.Type
	p.ToolUseID = r.ToolUseID
	switch {
	case r.Content.Type == "tool_search_tool_result_error", isReloadedResult(r.Content.JSON.ErrorCode):
		p.Content.OfRequestToolSearchToolResultError = &ToolSearchToolResultErrorParam{
			ErrorCode:    ToolSearchToolResultErrorCode(r.Content.ErrorCode),
			ErrorMessage: paramutil.ToOpt(r.Content.ErrorMessage, r.Content.JSON.ErrorMessage),
		}
		setExtraFields(p.Content.OfRequestToolSearchToolResultError, r.Content.AsResponseToolSearchToolResultError().JSON.ExtraFields)
	case r.Content.Type == "tool_search_tool_search_result", r.Content.Type == "":
		p.Content.OfRequestToolSearchToolSearchResultBlock = &ToolSearchToolSearchResultBlockParam{
			// tool_references is required, so send [] rather than omitting it.
			ToolReferences: make([]ToolReferenceBlockParam, 0, len(r.Content.ToolReferences)),
		}
		for _, block := range r.Content.ToolReferences {
			p.Content.OfRequestToolSearchToolSearchResultBlock.ToolReferences = append(
				p.Content.OfRequestToolSearchToolSearchResultBlock.ToolReferences,
				block.ToParam(),
			)
		}
		setExtraFields(p.Content.OfRequestToolSearchToolSearchResultBlock, r.Content.AsResponseToolSearchToolSearchResultBlock().JSON.ExtraFields)
	default:
		p.Content = param.Override[ToolSearchToolResultBlockParamContentUnion](json.RawMessage(r.Content.RawJSON()))
	}
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

func (r ToolReferenceBlock) ToParam() ToolReferenceBlockParam {
	var p ToolReferenceBlockParam
	p.Type = r.Type
	p.ToolName = r.ToolName
	setExtraFields(&p, r.JSON.ExtraFields)
	return p
}

// json.Marshal adds a blank error_code to a result and can lose its output.
func isReloadedResult(errorCode respjson.Field) bool {
	return errorCode.Raw() == `""`
}

func setExtraFields(p interface{ SetExtraFields(map[string]any) }, fields map[string]respjson.Field) {
	if len(fields) == 0 || isReloadedUnion(fields) {
		return
	}
	extras := make(map[string]any, len(fields))
	for key, field := range fields {
		extras[key] = json.RawMessage(field.Raw())
	}
	p.SetExtraFields(extras)
}

// json.Marshal writes every variant's fields on a union. The API never sends
// blank IDs or Go field names.
func isReloadedUnion(extras map[string]respjson.Field) bool {
	for key, field := range extras {
		isID := key == "id" || key == "tool_use_id" || key == "file_id" || key == "encrypted_index"
		if (isID && field.Raw() == `""`) || strings.HasPrefix(key, "Of") {
			return true
		}
	}
	return false
}
