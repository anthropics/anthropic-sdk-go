package anthropic

import (
	"encoding/json"

	"github.com/anthropics/anthropic-sdk-go/v2/internal/apijson"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/paramutil"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
)

// Returns the unmodified JSON received from the API
func (r BetaAdvisorMessageIterationUsage) RawJSON() string { return r.JSON.raw }
func (r *BetaAdvisorMessageIterationUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaAdvisorRedactedResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaAdvisorRedactedResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaAdvisorRedactedResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaAdvisorRedactedResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaAdvisorResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaAdvisorResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaAdvisorResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaAdvisorResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaAdvisorTool20260301) RawJSON() string { return r.JSON.raw }
func (r *BetaAdvisorTool20260301) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaAdvisorTool20260301 to a BetaAdvisorTool20260301Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaAdvisorTool20260301Param.Overrides()
func (r BetaAdvisorTool20260301) ToParam() BetaAdvisorTool20260301Param {
	return param.Override[BetaAdvisorTool20260301Param](json.RawMessage(r.RawJSON()))
}

func (r BetaAdvisorTool20260301Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaAdvisorTool20260301Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaAdvisorToolResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaAdvisorToolResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaAdvisorToolResultBlockContentUnion) AsResponseAdvisorToolResultError() (v BetaAdvisorToolResultErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaAdvisorToolResultBlockContentUnion) AsResponseAdvisorResultBlock() (v BetaAdvisorResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaAdvisorToolResultBlockContentUnion) AsResponseAdvisorRedactedResultBlock() (v BetaAdvisorRedactedResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaAdvisorToolResultBlockContentUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaAdvisorToolResultBlockContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaAdvisorToolResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaAdvisorToolResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaAdvisorToolResultBlockParamContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfRequestAdvisorToolResultError, u.OfRequestAdvisorResultBlock, u.OfRequestAdvisorRedactedResultBlock)
}
func (u *BetaAdvisorToolResultBlockParamContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaAdvisorToolResultBlockParamContentUnion) asAny() any {
	if !param.IsOmitted(u.OfRequestAdvisorToolResultError) {
		return u.OfRequestAdvisorToolResultError
	} else if !param.IsOmitted(u.OfRequestAdvisorResultBlock) {
		return u.OfRequestAdvisorResultBlock
	} else if !param.IsOmitted(u.OfRequestAdvisorRedactedResultBlock) {
		return u.OfRequestAdvisorRedactedResultBlock
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaAdvisorToolResultBlockParamContentUnion) GetErrorCode() *string {
	if vt := u.OfRequestAdvisorToolResultError; vt != nil {
		return (*string)(&vt.ErrorCode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaAdvisorToolResultBlockParamContentUnion) GetText() *string {
	if vt := u.OfRequestAdvisorResultBlock; vt != nil {
		return &vt.Text
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaAdvisorToolResultBlockParamContentUnion) GetEncryptedContent() *string {
	if vt := u.OfRequestAdvisorRedactedResultBlock; vt != nil {
		return &vt.EncryptedContent
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaAdvisorToolResultBlockParamContentUnion) GetType() *string {
	if vt := u.OfRequestAdvisorToolResultError; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfRequestAdvisorResultBlock; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfRequestAdvisorRedactedResultBlock; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaAdvisorToolResultBlockParamContentUnion) GetStopReason() *string {
	if vt := u.OfRequestAdvisorResultBlock; vt != nil && vt.StopReason.Valid() {
		return &vt.StopReason.Value
	} else if vt := u.OfRequestAdvisorRedactedResultBlock; vt != nil && vt.StopReason.Valid() {
		return &vt.StopReason.Value
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaAdvisorToolResultErrorObject) RawJSON() string { return r.JSON.raw }
func (r *BetaAdvisorToolResultErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaAdvisorToolResultErrorParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaAdvisorToolResultErrorParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaAllThinkingTurnsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaAllThinkingTurnsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaAssistantMessageParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaAssistantMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBase64ImageSource) RawJSON() string { return r.JSON.raw }
func (r *BetaBase64ImageSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBase64ImageSource to a BetaBase64ImageSourceParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBase64ImageSourceParam.Overrides()
func (r BetaBase64ImageSource) ToParam() BetaBase64ImageSourceParam {
	return param.Override[BetaBase64ImageSourceParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBase64ImageSourceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBase64ImageSourceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBase64PDFSource) RawJSON() string { return r.JSON.raw }
func (r *BetaBase64PDFSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBase64PDFSource to a BetaBase64PDFSourceParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBase64PDFSourceParam.Overrides()
func (r BetaBase64PDFSource) ToParam() BetaBase64PDFSourceParam {
	return param.Override[BetaBase64PDFSourceParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBase64PDFSourceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBase64PDFSourceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBashCodeExecutionOutputBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBashCodeExecutionOutputBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaBashCodeExecutionOutputBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBashCodeExecutionOutputBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBashCodeExecutionResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBashCodeExecutionResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaBashCodeExecutionResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBashCodeExecutionResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBashCodeExecutionToolResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBashCodeExecutionToolResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaBashCodeExecutionToolResultBlockContentUnion) AsResponseBashCodeExecutionToolResultError() (v BetaBashCodeExecutionToolResultErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBashCodeExecutionToolResultBlockContentUnion) AsResponseBashCodeExecutionResultBlock() (v BetaBashCodeExecutionResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaBashCodeExecutionToolResultBlockContentUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaBashCodeExecutionToolResultBlockContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaBashCodeExecutionToolResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBashCodeExecutionToolResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaBashCodeExecutionToolResultBlockParamContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfRequestBashCodeExecutionToolResultError, u.OfRequestBashCodeExecutionResultBlock)
}
func (u *BetaBashCodeExecutionToolResultBlockParamContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaBashCodeExecutionToolResultBlockParamContentUnion) asAny() any {
	if !param.IsOmitted(u.OfRequestBashCodeExecutionToolResultError) {
		return u.OfRequestBashCodeExecutionToolResultError
	} else if !param.IsOmitted(u.OfRequestBashCodeExecutionResultBlock) {
		return u.OfRequestBashCodeExecutionResultBlock
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBashCodeExecutionToolResultBlockParamContentUnion) GetErrorCode() *string {
	if vt := u.OfRequestBashCodeExecutionToolResultError; vt != nil {
		return (*string)(&vt.ErrorCode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBashCodeExecutionToolResultBlockParamContentUnion) GetContent() []BetaBashCodeExecutionOutputBlockParam {
	if vt := u.OfRequestBashCodeExecutionResultBlock; vt != nil {
		return vt.Content
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBashCodeExecutionToolResultBlockParamContentUnion) GetReturnCode() *int64 {
	if vt := u.OfRequestBashCodeExecutionResultBlock; vt != nil {
		return &vt.ReturnCode
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBashCodeExecutionToolResultBlockParamContentUnion) GetStderr() *string {
	if vt := u.OfRequestBashCodeExecutionResultBlock; vt != nil {
		return &vt.Stderr
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBashCodeExecutionToolResultBlockParamContentUnion) GetStdout() *string {
	if vt := u.OfRequestBashCodeExecutionResultBlock; vt != nil {
		return &vt.Stdout
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBashCodeExecutionToolResultBlockParamContentUnion) GetType() *string {
	if vt := u.OfRequestBashCodeExecutionToolResultError; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfRequestBashCodeExecutionResultBlock; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaBashCodeExecutionToolResultErrorObject) RawJSON() string { return r.JSON.raw }
func (r *BetaBashCodeExecutionToolResultErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaBashCodeExecutionToolResultErrorParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBashCodeExecutionToolResultErrorParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaBillingPolicyParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBillingPolicyParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaBrowserClickTarget is implemented by each variant of
// [BetaBrowserClickTargetUnion] to add type safety for the return type of
// [BetaBrowserClickTargetUnion.AsAny]
type anyBetaBrowserClickTarget interface {
	implBetaBrowserClickTargetUnion()
}

func (BetaBrowserCoordinateTarget) implBetaBrowserClickTargetUnion() {}
func (BetaBrowserRefTarget) implBetaBrowserClickTargetUnion()        {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaBrowserClickTargetUnion.AsAny().(type) {
//	case anthropic.BetaBrowserCoordinateTarget:
//	case anthropic.BetaBrowserRefTarget:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaBrowserClickTargetUnion) AsAny() anyBetaBrowserClickTarget {
	switch u.Type {
	case "coordinate":
		return u.AsCoordinate()
	case "ref":
		return u.AsRef()
	}
	return nil
}

func (u BetaBrowserClickTargetUnion) AsCoordinate() (v BetaBrowserCoordinateTarget) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserClickTargetUnion) AsRef() (v BetaBrowserRefTarget) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaBrowserClickTargetUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaBrowserClickTargetUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserCloseTabConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserCloseTabConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserCloseTabConfig to a
// BetaBrowserCloseTabConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserCloseTabConfigParam.Overrides()
func (r BetaBrowserCloseTabConfig) ToParam() BetaBrowserCloseTabConfigParam {
	return param.Override[BetaBrowserCloseTabConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserCloseTabConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserCloseTabConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserCloseTabInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserCloseTabInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserCloseTabToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserCloseTabToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserCoordinateTarget) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserCoordinateTarget) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserDoubleClickConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserDoubleClickConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserDoubleClickConfig to a
// BetaBrowserDoubleClickConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserDoubleClickConfigParam.Overrides()
func (r BetaBrowserDoubleClickConfig) ToParam() BetaBrowserDoubleClickConfigParam {
	return param.Override[BetaBrowserDoubleClickConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserDoubleClickConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserDoubleClickConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserDoubleClickInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserDoubleClickInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserDoubleClickToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserDoubleClickToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserFileUploadConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserFileUploadConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserFileUploadConfig to a
// BetaBrowserFileUploadConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserFileUploadConfigParam.Overrides()
func (r BetaBrowserFileUploadConfig) ToParam() BetaBrowserFileUploadConfigParam {
	return param.Override[BetaBrowserFileUploadConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserFileUploadConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserFileUploadConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserFileUploadInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserFileUploadInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserFileUploadToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserFileUploadToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserFindConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserFindConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserFindConfig to a BetaBrowserFindConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserFindConfigParam.Overrides()
func (r BetaBrowserFindConfig) ToParam() BetaBrowserFindConfigParam {
	return param.Override[BetaBrowserFindConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserFindConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserFindConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserFindInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserFindInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserFindToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserFindToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserFormInputConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserFormInputConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserFormInputConfig to a
// BetaBrowserFormInputConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserFormInputConfigParam.Overrides()
func (r BetaBrowserFormInputConfig) ToParam() BetaBrowserFormInputConfigParam {
	return param.Override[BetaBrowserFormInputConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserFormInputConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserFormInputConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserFormInputInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserFormInputInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserFormInputToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserFormInputToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaBrowserFormInputValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserFormInputValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserFormInputValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaBrowserFormInputValueUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaBrowserFormInputValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserGetPageTextConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserGetPageTextConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserGetPageTextConfig to a
// BetaBrowserGetPageTextConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserGetPageTextConfigParam.Overrides()
func (r BetaBrowserGetPageTextConfig) ToParam() BetaBrowserGetPageTextConfigParam {
	return param.Override[BetaBrowserGetPageTextConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserGetPageTextConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserGetPageTextConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserGetPageTextInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserGetPageTextInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserGetPageTextToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserGetPageTextToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserHoldKeyConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserHoldKeyConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserHoldKeyConfig to a
// BetaBrowserHoldKeyConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserHoldKeyConfigParam.Overrides()
func (r BetaBrowserHoldKeyConfig) ToParam() BetaBrowserHoldKeyConfigParam {
	return param.Override[BetaBrowserHoldKeyConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserHoldKeyConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserHoldKeyConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserHoldKeyInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserHoldKeyInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserHoldKeyToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserHoldKeyToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserHoverConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserHoverConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserHoverConfig to a BetaBrowserHoverConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserHoverConfigParam.Overrides()
func (r BetaBrowserHoverConfig) ToParam() BetaBrowserHoverConfigParam {
	return param.Override[BetaBrowserHoverConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserHoverConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserHoverConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserHoverInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserHoverInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserHoverToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserHoverToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserJavascriptExecConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserJavascriptExecConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserJavascriptExecConfig to a
// BetaBrowserJavascriptExecConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserJavascriptExecConfigParam.Overrides()
func (r BetaBrowserJavascriptExecConfig) ToParam() BetaBrowserJavascriptExecConfigParam {
	return param.Override[BetaBrowserJavascriptExecConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserJavascriptExecConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserJavascriptExecConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserJavascriptExecInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserJavascriptExecInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserJavascriptExecToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserJavascriptExecToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserKeyConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserKeyConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserKeyConfig to a BetaBrowserKeyConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserKeyConfigParam.Overrides()
func (r BetaBrowserKeyConfig) ToParam() BetaBrowserKeyConfigParam {
	return param.Override[BetaBrowserKeyConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserKeyConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserKeyConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserKeyInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserKeyInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserKeyToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserKeyToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserLeftClickConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserLeftClickConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserLeftClickConfig to a
// BetaBrowserLeftClickConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserLeftClickConfigParam.Overrides()
func (r BetaBrowserLeftClickConfig) ToParam() BetaBrowserLeftClickConfigParam {
	return param.Override[BetaBrowserLeftClickConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserLeftClickConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserLeftClickConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserLeftClickDragConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserLeftClickDragConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserLeftClickDragConfig to a
// BetaBrowserLeftClickDragConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserLeftClickDragConfigParam.Overrides()
func (r BetaBrowserLeftClickDragConfig) ToParam() BetaBrowserLeftClickDragConfigParam {
	return param.Override[BetaBrowserLeftClickDragConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserLeftClickDragConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserLeftClickDragConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserLeftClickDragInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserLeftClickDragInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserLeftClickDragToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserLeftClickDragToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserLeftClickInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserLeftClickInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserLeftClickToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserLeftClickToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserLeftMouseDownConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserLeftMouseDownConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserLeftMouseDownConfig to a
// BetaBrowserLeftMouseDownConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserLeftMouseDownConfigParam.Overrides()
func (r BetaBrowserLeftMouseDownConfig) ToParam() BetaBrowserLeftMouseDownConfigParam {
	return param.Override[BetaBrowserLeftMouseDownConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserLeftMouseDownConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserLeftMouseDownConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserLeftMouseDownInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserLeftMouseDownInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserLeftMouseDownToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserLeftMouseDownToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserLeftMouseUpConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserLeftMouseUpConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserLeftMouseUpConfig to a
// BetaBrowserLeftMouseUpConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserLeftMouseUpConfigParam.Overrides()
func (r BetaBrowserLeftMouseUpConfig) ToParam() BetaBrowserLeftMouseUpConfigParam {
	return param.Override[BetaBrowserLeftMouseUpConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserLeftMouseUpConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserLeftMouseUpConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserLeftMouseUpInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserLeftMouseUpInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserLeftMouseUpToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserLeftMouseUpToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserListTabsConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserListTabsConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserListTabsConfig to a
// BetaBrowserListTabsConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserListTabsConfigParam.Overrides()
func (r BetaBrowserListTabsConfig) ToParam() BetaBrowserListTabsConfigParam {
	return param.Override[BetaBrowserListTabsConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserListTabsConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserListTabsConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserListTabsInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserListTabsInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserListTabsToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserListTabsToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserMiddleClickConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserMiddleClickConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserMiddleClickConfig to a
// BetaBrowserMiddleClickConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserMiddleClickConfigParam.Overrides()
func (r BetaBrowserMiddleClickConfig) ToParam() BetaBrowserMiddleClickConfigParam {
	return param.Override[BetaBrowserMiddleClickConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserMiddleClickConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserMiddleClickConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserMiddleClickInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserMiddleClickInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserMiddleClickToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserMiddleClickToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserMouseMoveConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserMouseMoveConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserMouseMoveConfig to a
// BetaBrowserMouseMoveConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserMouseMoveConfigParam.Overrides()
func (r BetaBrowserMouseMoveConfig) ToParam() BetaBrowserMouseMoveConfigParam {
	return param.Override[BetaBrowserMouseMoveConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserMouseMoveConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserMouseMoveConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserMouseMoveInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserMouseMoveInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserMouseMoveToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserMouseMoveToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserNavigateConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserNavigateConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserNavigateConfig to a
// BetaBrowserNavigateConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserNavigateConfigParam.Overrides()
func (r BetaBrowserNavigateConfig) ToParam() BetaBrowserNavigateConfigParam {
	return param.Override[BetaBrowserNavigateConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserNavigateConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserNavigateConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserNavigateInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserNavigateInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserNavigateToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserNavigateToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserNewTabConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserNewTabConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserNewTabConfig to a BetaBrowserNewTabConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserNewTabConfigParam.Overrides()
func (r BetaBrowserNewTabConfig) ToParam() BetaBrowserNewTabConfigParam {
	return param.Override[BetaBrowserNewTabConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserNewTabConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserNewTabConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserNewTabInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserNewTabInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserNewTabToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserNewTabToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserReadConsoleConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserReadConsoleConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserReadConsoleConfig to a
// BetaBrowserReadConsoleConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserReadConsoleConfigParam.Overrides()
func (r BetaBrowserReadConsoleConfig) ToParam() BetaBrowserReadConsoleConfigParam {
	return param.Override[BetaBrowserReadConsoleConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserReadConsoleConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserReadConsoleConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserReadConsoleInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserReadConsoleInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserReadConsoleToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserReadConsoleToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserReadNetworkConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserReadNetworkConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserReadNetworkConfig to a
// BetaBrowserReadNetworkConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserReadNetworkConfigParam.Overrides()
func (r BetaBrowserReadNetworkConfig) ToParam() BetaBrowserReadNetworkConfigParam {
	return param.Override[BetaBrowserReadNetworkConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserReadNetworkConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserReadNetworkConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserReadNetworkInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserReadNetworkInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserReadNetworkToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserReadNetworkToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserReadPageConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserReadPageConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserReadPageConfig to a
// BetaBrowserReadPageConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserReadPageConfigParam.Overrides()
func (r BetaBrowserReadPageConfig) ToParam() BetaBrowserReadPageConfigParam {
	return param.Override[BetaBrowserReadPageConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserReadPageConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserReadPageConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserReadPageInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserReadPageInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserReadPageToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserReadPageToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserRefTarget) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserRefTarget) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserRightClickConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserRightClickConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserRightClickConfig to a
// BetaBrowserRightClickConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserRightClickConfigParam.Overrides()
func (r BetaBrowserRightClickConfig) ToParam() BetaBrowserRightClickConfigParam {
	return param.Override[BetaBrowserRightClickConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserRightClickConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserRightClickConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserRightClickInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserRightClickInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserRightClickToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserRightClickToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserScreenshotConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserScreenshotConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserScreenshotConfig to a
// BetaBrowserScreenshotConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserScreenshotConfigParam.Overrides()
func (r BetaBrowserScreenshotConfig) ToParam() BetaBrowserScreenshotConfigParam {
	return param.Override[BetaBrowserScreenshotConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserScreenshotConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserScreenshotConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserScreenshotInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserScreenshotInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserScreenshotToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserScreenshotToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserScrollConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserScrollConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserScrollConfig to a BetaBrowserScrollConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserScrollConfigParam.Overrides()
func (r BetaBrowserScrollConfig) ToParam() BetaBrowserScrollConfigParam {
	return param.Override[BetaBrowserScrollConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserScrollConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserScrollConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserScrollInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserScrollInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserScrollToConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserScrollToConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserScrollToConfig to a
// BetaBrowserScrollToConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserScrollToConfigParam.Overrides()
func (r BetaBrowserScrollToConfig) ToParam() BetaBrowserScrollToConfigParam {
	return param.Override[BetaBrowserScrollToConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserScrollToConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserScrollToConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserScrollToInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserScrollToInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserScrollToToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserScrollToToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserScrollToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserScrollToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaBrowserStateBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserStateBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaBrowserStateChangeUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfTabOpened, u.OfDownloadStarted, u.OfDownloadCompleted, u.OfDownloadFailed)
}
func (u *BetaBrowserStateChangeUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaBrowserStateChangeUnionParam) asAny() any {
	if !param.IsOmitted(u.OfTabOpened) {
		return u.OfTabOpened
	} else if !param.IsOmitted(u.OfDownloadStarted) {
		return u.OfDownloadStarted
	} else if !param.IsOmitted(u.OfDownloadCompleted) {
		return u.OfDownloadCompleted
	} else if !param.IsOmitted(u.OfDownloadFailed) {
		return u.OfDownloadFailed
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBrowserStateChangeUnionParam) GetTabID() *string {
	if vt := u.OfTabOpened; vt != nil {
		return &vt.TabID
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBrowserStateChangeUnionParam) GetPath() *string {
	if vt := u.OfDownloadCompleted; vt != nil && vt.Path.Valid() {
		return &vt.Path.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBrowserStateChangeUnionParam) GetSizeBytes() *int64 {
	if vt := u.OfDownloadCompleted; vt != nil && vt.SizeBytes.Valid() {
		return &vt.SizeBytes.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBrowserStateChangeUnionParam) GetError() *string {
	if vt := u.OfDownloadFailed; vt != nil && vt.Error.Valid() {
		return &vt.Error.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBrowserStateChangeUnionParam) GetType() *string {
	if vt := u.OfTabOpened; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfDownloadStarted; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfDownloadCompleted; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfDownloadFailed; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBrowserStateChangeUnionParam) GetDownloadID() *string {
	if vt := u.OfDownloadStarted; vt != nil {
		return (*string)(&vt.DownloadID)
	} else if vt := u.OfDownloadCompleted; vt != nil {
		return (*string)(&vt.DownloadID)
	} else if vt := u.OfDownloadFailed; vt != nil {
		return (*string)(&vt.DownloadID)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaBrowserStateChangeUnionParam) GetURL() *string {
	if vt := u.OfDownloadStarted; vt != nil {
		return (*string)(&vt.URL)
	} else if vt := u.OfDownloadCompleted; vt != nil {
		return (*string)(&vt.URL)
	} else if vt := u.OfDownloadFailed; vt != nil {
		return (*string)(&vt.URL)
	}
	return nil
}

func (r BetaBrowserStateChangeDownloadCompletedParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserStateChangeDownloadCompletedParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaBrowserStateChangeDownloadFailedParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserStateChangeDownloadFailedParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaBrowserStateChangeDownloadStartedParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserStateChangeDownloadStartedParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaBrowserStateChangeTabOpenedParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserStateChangeTabOpenedParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaBrowserStateTabEntryParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserStateTabEntryParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserSwitchTabConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserSwitchTabConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserSwitchTabConfig to a
// BetaBrowserSwitchTabConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserSwitchTabConfigParam.Overrides()
func (r BetaBrowserSwitchTabConfig) ToParam() BetaBrowserSwitchTabConfigParam {
	return param.Override[BetaBrowserSwitchTabConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserSwitchTabConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserSwitchTabConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserSwitchTabInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserSwitchTabInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserSwitchTabToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserSwitchTabToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaBrowserToolUseBlock is implemented by each variant of
// [BetaBrowserToolUseBlockUnion] to add type safety for the return type of
// [BetaBrowserToolUseBlockUnion.AsAny]
type anyBetaBrowserToolUseBlock interface {
	implBetaBrowserToolUseBlockUnion()
}

func (BetaBrowserNavigateToolUseBlock) implBetaBrowserToolUseBlockUnion()       {}
func (BetaBrowserListTabsToolUseBlock) implBetaBrowserToolUseBlockUnion()       {}
func (BetaBrowserNewTabToolUseBlock) implBetaBrowserToolUseBlockUnion()         {}
func (BetaBrowserSwitchTabToolUseBlock) implBetaBrowserToolUseBlockUnion()      {}
func (BetaBrowserCloseTabToolUseBlock) implBetaBrowserToolUseBlockUnion()       {}
func (BetaBrowserReadPageToolUseBlock) implBetaBrowserToolUseBlockUnion()       {}
func (BetaBrowserGetPageTextToolUseBlock) implBetaBrowserToolUseBlockUnion()    {}
func (BetaBrowserReadConsoleToolUseBlock) implBetaBrowserToolUseBlockUnion()    {}
func (BetaBrowserReadNetworkToolUseBlock) implBetaBrowserToolUseBlockUnion()    {}
func (BetaBrowserFindToolUseBlock) implBetaBrowserToolUseBlockUnion()           {}
func (BetaBrowserFormInputToolUseBlock) implBetaBrowserToolUseBlockUnion()      {}
func (BetaBrowserFileUploadToolUseBlock) implBetaBrowserToolUseBlockUnion()     {}
func (BetaBrowserScrollToToolUseBlock) implBetaBrowserToolUseBlockUnion()       {}
func (BetaBrowserScreenshotToolUseBlock) implBetaBrowserToolUseBlockUnion()     {}
func (BetaBrowserZoomToolUseBlock) implBetaBrowserToolUseBlockUnion()           {}
func (BetaBrowserLeftClickToolUseBlock) implBetaBrowserToolUseBlockUnion()      {}
func (BetaBrowserRightClickToolUseBlock) implBetaBrowserToolUseBlockUnion()     {}
func (BetaBrowserMiddleClickToolUseBlock) implBetaBrowserToolUseBlockUnion()    {}
func (BetaBrowserDoubleClickToolUseBlock) implBetaBrowserToolUseBlockUnion()    {}
func (BetaBrowserTripleClickToolUseBlock) implBetaBrowserToolUseBlockUnion()    {}
func (BetaBrowserHoverToolUseBlock) implBetaBrowserToolUseBlockUnion()          {}
func (BetaBrowserLeftClickDragToolUseBlock) implBetaBrowserToolUseBlockUnion()  {}
func (BetaBrowserLeftMouseDownToolUseBlock) implBetaBrowserToolUseBlockUnion()  {}
func (BetaBrowserLeftMouseUpToolUseBlock) implBetaBrowserToolUseBlockUnion()    {}
func (BetaBrowserMouseMoveToolUseBlock) implBetaBrowserToolUseBlockUnion()      {}
func (BetaBrowserScrollToolUseBlock) implBetaBrowserToolUseBlockUnion()         {}
func (BetaBrowserTypeToolUseBlock) implBetaBrowserToolUseBlockUnion()           {}
func (BetaBrowserKeyToolUseBlock) implBetaBrowserToolUseBlockUnion()            {}
func (BetaBrowserHoldKeyToolUseBlock) implBetaBrowserToolUseBlockUnion()        {}
func (BetaBrowserWaitToolUseBlock) implBetaBrowserToolUseBlockUnion()           {}
func (BetaBrowserJavascriptExecToolUseBlock) implBetaBrowserToolUseBlockUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaBrowserToolUseBlockUnion.AsAny().(type) {
//	case anthropic.BetaBrowserNavigateToolUseBlock:
//	case anthropic.BetaBrowserListTabsToolUseBlock:
//	case anthropic.BetaBrowserNewTabToolUseBlock:
//	case anthropic.BetaBrowserSwitchTabToolUseBlock:
//	case anthropic.BetaBrowserCloseTabToolUseBlock:
//	case anthropic.BetaBrowserReadPageToolUseBlock:
//	case anthropic.BetaBrowserGetPageTextToolUseBlock:
//	case anthropic.BetaBrowserReadConsoleToolUseBlock:
//	case anthropic.BetaBrowserReadNetworkToolUseBlock:
//	case anthropic.BetaBrowserFindToolUseBlock:
//	case anthropic.BetaBrowserFormInputToolUseBlock:
//	case anthropic.BetaBrowserFileUploadToolUseBlock:
//	case anthropic.BetaBrowserScrollToToolUseBlock:
//	case anthropic.BetaBrowserScreenshotToolUseBlock:
//	case anthropic.BetaBrowserZoomToolUseBlock:
//	case anthropic.BetaBrowserLeftClickToolUseBlock:
//	case anthropic.BetaBrowserRightClickToolUseBlock:
//	case anthropic.BetaBrowserMiddleClickToolUseBlock:
//	case anthropic.BetaBrowserDoubleClickToolUseBlock:
//	case anthropic.BetaBrowserTripleClickToolUseBlock:
//	case anthropic.BetaBrowserHoverToolUseBlock:
//	case anthropic.BetaBrowserLeftClickDragToolUseBlock:
//	case anthropic.BetaBrowserLeftMouseDownToolUseBlock:
//	case anthropic.BetaBrowserLeftMouseUpToolUseBlock:
//	case anthropic.BetaBrowserMouseMoveToolUseBlock:
//	case anthropic.BetaBrowserScrollToolUseBlock:
//	case anthropic.BetaBrowserTypeToolUseBlock:
//	case anthropic.BetaBrowserKeyToolUseBlock:
//	case anthropic.BetaBrowserHoldKeyToolUseBlock:
//	case anthropic.BetaBrowserWaitToolUseBlock:
//	case anthropic.BetaBrowserJavascriptExecToolUseBlock:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaBrowserToolUseBlockUnion) AsAny() anyBetaBrowserToolUseBlock {
	switch u.Name {
	case "navigate":
		return u.AsNavigate()
	case "list_tabs":
		return u.AsListTabs()
	case "new_tab":
		return u.AsNewTab()
	case "switch_tab":
		return u.AsSwitchTab()
	case "close_tab":
		return u.AsCloseTab()
	case "read_page":
		return u.AsReadPage()
	case "get_page_text":
		return u.AsGetPageText()
	case "read_console":
		return u.AsReadConsole()
	case "read_network":
		return u.AsReadNetwork()
	case "find":
		return u.AsFind()
	case "form_input":
		return u.AsFormInput()
	case "file_upload":
		return u.AsFileUpload()
	case "scroll_to":
		return u.AsScrollTo()
	case "screenshot":
		return u.AsScreenshot()
	case "zoom":
		return u.AsZoom()
	case "left_click":
		return u.AsLeftClick()
	case "right_click":
		return u.AsRightClick()
	case "middle_click":
		return u.AsMiddleClick()
	case "double_click":
		return u.AsDoubleClick()
	case "triple_click":
		return u.AsTripleClick()
	case "hover":
		return u.AsHover()
	case "left_click_drag":
		return u.AsLeftClickDrag()
	case "left_mouse_down":
		return u.AsLeftMouseDown()
	case "left_mouse_up":
		return u.AsLeftMouseUp()
	case "mouse_move":
		return u.AsMouseMove()
	case "scroll":
		return u.AsScroll()
	case "type":
		return u.AsType()
	case "key":
		return u.AsKey()
	case "hold_key":
		return u.AsHoldKey()
	case "wait":
		return u.AsWait()
	case "javascript_exec":
		return u.AsJavascriptExec()
	}
	return nil
}

func (u BetaBrowserToolUseBlockUnion) AsNavigate() (v BetaBrowserNavigateToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsListTabs() (v BetaBrowserListTabsToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsNewTab() (v BetaBrowserNewTabToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsSwitchTab() (v BetaBrowserSwitchTabToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsCloseTab() (v BetaBrowserCloseTabToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsReadPage() (v BetaBrowserReadPageToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsGetPageText() (v BetaBrowserGetPageTextToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsReadConsole() (v BetaBrowserReadConsoleToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsReadNetwork() (v BetaBrowserReadNetworkToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsFind() (v BetaBrowserFindToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsFormInput() (v BetaBrowserFormInputToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsFileUpload() (v BetaBrowserFileUploadToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsScrollTo() (v BetaBrowserScrollToToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsScreenshot() (v BetaBrowserScreenshotToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsZoom() (v BetaBrowserZoomToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsLeftClick() (v BetaBrowserLeftClickToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsRightClick() (v BetaBrowserRightClickToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsMiddleClick() (v BetaBrowserMiddleClickToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsDoubleClick() (v BetaBrowserDoubleClickToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsTripleClick() (v BetaBrowserTripleClickToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsHover() (v BetaBrowserHoverToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsLeftClickDrag() (v BetaBrowserLeftClickDragToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsLeftMouseDown() (v BetaBrowserLeftMouseDownToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsLeftMouseUp() (v BetaBrowserLeftMouseUpToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsMouseMove() (v BetaBrowserMouseMoveToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsScroll() (v BetaBrowserScrollToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsType() (v BetaBrowserTypeToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsKey() (v BetaBrowserKeyToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsHoldKey() (v BetaBrowserHoldKeyToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsWait() (v BetaBrowserWaitToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaBrowserToolUseBlockUnion) AsJavascriptExec() (v BetaBrowserJavascriptExecToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaBrowserToolUseBlockUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaBrowserToolUseBlockUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaBrowserToolUseBlockUnionInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaBrowserToolUseBlockUnionInputTarget) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserToolset20260801) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserToolset20260801) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserToolset20260801 to a
// BetaBrowserToolset20260801Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserToolset20260801Param.Overrides()
func (r BetaBrowserToolset20260801) ToParam() BetaBrowserToolset20260801Param {
	return param.Override[BetaBrowserToolset20260801Param](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserToolset20260801Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserToolset20260801Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserToolsetConfigs) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserToolsetConfigs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserToolsetConfigs to a
// BetaBrowserToolsetConfigsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserToolsetConfigsParam.Overrides()
func (r BetaBrowserToolsetConfigs) ToParam() BetaBrowserToolsetConfigsParam {
	return param.Override[BetaBrowserToolsetConfigsParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserToolsetConfigsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserToolsetConfigsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserTripleClickConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserTripleClickConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserTripleClickConfig to a
// BetaBrowserTripleClickConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserTripleClickConfigParam.Overrides()
func (r BetaBrowserTripleClickConfig) ToParam() BetaBrowserTripleClickConfigParam {
	return param.Override[BetaBrowserTripleClickConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserTripleClickConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserTripleClickConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserTripleClickInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserTripleClickInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserTripleClickToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserTripleClickToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserTypeConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserTypeConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserTypeConfig to a BetaBrowserTypeConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserTypeConfigParam.Overrides()
func (r BetaBrowserTypeConfig) ToParam() BetaBrowserTypeConfigParam {
	return param.Override[BetaBrowserTypeConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserTypeConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserTypeConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserTypeInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserTypeInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserTypeToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserTypeToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserWaitConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserWaitConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserWaitConfig to a BetaBrowserWaitConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserWaitConfigParam.Overrides()
func (r BetaBrowserWaitConfig) ToParam() BetaBrowserWaitConfigParam {
	return param.Override[BetaBrowserWaitConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserWaitConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserWaitConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserWaitInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserWaitInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserWaitToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserWaitToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserZoomConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserZoomConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaBrowserZoomConfig to a BetaBrowserZoomConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaBrowserZoomConfigParam.Overrides()
func (r BetaBrowserZoomConfig) ToParam() BetaBrowserZoomConfigParam {
	return param.Override[BetaBrowserZoomConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaBrowserZoomConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaBrowserZoomConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserZoomInput) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserZoomInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaBrowserZoomToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaBrowserZoomToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCacheControlEphemeral) RawJSON() string { return r.JSON.raw }
func (r *BetaCacheControlEphemeral) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaCacheControlEphemeral to a
// BetaCacheControlEphemeralParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaCacheControlEphemeralParam.Overrides()
func (r BetaCacheControlEphemeral) ToParam() BetaCacheControlEphemeralParam {
	return param.Override[BetaCacheControlEphemeralParam](json.RawMessage(r.RawJSON()))
}

func (r BetaCacheControlEphemeralParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCacheControlEphemeralParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCacheCreation) RawJSON() string { return r.JSON.raw }
func (r *BetaCacheCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCacheMissMessagesChanged) RawJSON() string { return r.JSON.raw }
func (r *BetaCacheMissMessagesChanged) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCacheMissModelChanged) RawJSON() string { return r.JSON.raw }
func (r *BetaCacheMissModelChanged) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCacheMissPreviousMessageNotFound) RawJSON() string { return r.JSON.raw }
func (r *BetaCacheMissPreviousMessageNotFound) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaCacheMissReason is implemented by each variant of
// [BetaCacheMissReasonUnion] to add type safety for the return type of
// [BetaCacheMissReasonUnion.AsAny]
type anyBetaCacheMissReason interface {
	implBetaCacheMissReasonUnion()
}

func (BetaCacheMissModelChanged) implBetaCacheMissReasonUnion()            {}
func (BetaCacheMissSystemChanged) implBetaCacheMissReasonUnion()           {}
func (BetaCacheMissToolsChanged) implBetaCacheMissReasonUnion()            {}
func (BetaCacheMissMessagesChanged) implBetaCacheMissReasonUnion()         {}
func (BetaCacheMissPreviousMessageNotFound) implBetaCacheMissReasonUnion() {}
func (BetaCacheMissUnavailable) implBetaCacheMissReasonUnion()             {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaCacheMissReasonUnion.AsAny().(type) {
//	case anthropic.BetaCacheMissModelChanged:
//	case anthropic.BetaCacheMissSystemChanged:
//	case anthropic.BetaCacheMissToolsChanged:
//	case anthropic.BetaCacheMissMessagesChanged:
//	case anthropic.BetaCacheMissPreviousMessageNotFound:
//	case anthropic.BetaCacheMissUnavailable:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaCacheMissReasonUnion) AsAny() anyBetaCacheMissReason {
	switch u.Type {
	case "model_changed":
		return u.AsModelChanged()
	case "system_changed":
		return u.AsSystemChanged()
	case "tools_changed":
		return u.AsToolsChanged()
	case "messages_changed":
		return u.AsMessagesChanged()
	case "previous_message_not_found":
		return u.AsPreviousMessageNotFound()
	case "unavailable":
		return u.AsUnavailable()
	}
	return nil
}

func (u BetaCacheMissReasonUnion) AsModelChanged() (v BetaCacheMissModelChanged) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaCacheMissReasonUnion) AsSystemChanged() (v BetaCacheMissSystemChanged) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaCacheMissReasonUnion) AsToolsChanged() (v BetaCacheMissToolsChanged) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaCacheMissReasonUnion) AsMessagesChanged() (v BetaCacheMissMessagesChanged) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaCacheMissReasonUnion) AsPreviousMessageNotFound() (v BetaCacheMissPreviousMessageNotFound) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaCacheMissReasonUnion) AsUnavailable() (v BetaCacheMissUnavailable) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaCacheMissReasonUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaCacheMissReasonUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCacheMissSystemChanged) RawJSON() string { return r.JSON.raw }
func (r *BetaCacheMissSystemChanged) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCacheMissToolsChanged) RawJSON() string { return r.JSON.raw }
func (r *BetaCacheMissToolsChanged) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCacheMissUnavailable) RawJSON() string { return r.JSON.raw }
func (r *BetaCacheMissUnavailable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCitationCharLocation) RawJSON() string { return r.JSON.raw }
func (r *BetaCitationCharLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaCitationCharLocationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCitationCharLocationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCitationConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaCitationConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCitationContentBlockLocation) RawJSON() string { return r.JSON.raw }
func (r *BetaCitationContentBlockLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaCitationContentBlockLocationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCitationContentBlockLocationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCitationPageLocation) RawJSON() string { return r.JSON.raw }
func (r *BetaCitationPageLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaCitationPageLocationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCitationPageLocationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCitationSearchResultLocation) RawJSON() string { return r.JSON.raw }
func (r *BetaCitationSearchResultLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaCitationSearchResultLocationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCitationSearchResultLocationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaCitationWebSearchResultLocationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCitationWebSearchResultLocationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCitationsConfigParamResp) RawJSON() string { return r.JSON.raw }
func (r *BetaCitationsConfigParamResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaCitationsConfigParamResp to a
// BetaCitationsConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaCitationsConfigParam.Overrides()
func (r BetaCitationsConfigParamResp) ToParam() BetaCitationsConfigParam {
	return param.Override[BetaCitationsConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaCitationsConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCitationsConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCitationsDelta) RawJSON() string { return r.JSON.raw }
func (r *BetaCitationsDelta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaCitationsDeltaCitation is implemented by each variant of
// [BetaCitationsDeltaCitationUnion] to add type safety for the return type of
// [BetaCitationsDeltaCitationUnion.AsAny]
type anyBetaCitationsDeltaCitation interface {
	implBetaCitationsDeltaCitationUnion()
}

func (BetaCitationCharLocation) implBetaCitationsDeltaCitationUnion()             {}
func (BetaCitationPageLocation) implBetaCitationsDeltaCitationUnion()             {}
func (BetaCitationContentBlockLocation) implBetaCitationsDeltaCitationUnion()     {}
func (BetaCitationsWebSearchResultLocation) implBetaCitationsDeltaCitationUnion() {}
func (BetaCitationSearchResultLocation) implBetaCitationsDeltaCitationUnion()     {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaCitationsDeltaCitationUnion.AsAny().(type) {
//	case anthropic.BetaCitationCharLocation:
//	case anthropic.BetaCitationPageLocation:
//	case anthropic.BetaCitationContentBlockLocation:
//	case anthropic.BetaCitationsWebSearchResultLocation:
//	case anthropic.BetaCitationSearchResultLocation:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaCitationsDeltaCitationUnion) AsAny() anyBetaCitationsDeltaCitation {
	switch u.Type {
	case "char_location":
		return u.AsCharLocation()
	case "page_location":
		return u.AsPageLocation()
	case "content_block_location":
		return u.AsContentBlockLocation()
	case "web_search_result_location":
		return u.AsWebSearchResultLocation()
	case "search_result_location":
		return u.AsSearchResultLocation()
	}
	return nil
}

func (u BetaCitationsDeltaCitationUnion) AsCharLocation() (v BetaCitationCharLocation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaCitationsDeltaCitationUnion) AsPageLocation() (v BetaCitationPageLocation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaCitationsDeltaCitationUnion) AsContentBlockLocation() (v BetaCitationContentBlockLocation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaCitationsDeltaCitationUnion) AsWebSearchResultLocation() (v BetaCitationsWebSearchResultLocation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaCitationsDeltaCitationUnion) AsSearchResultLocation() (v BetaCitationSearchResultLocation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaCitationsDeltaCitationUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaCitationsDeltaCitationUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCitationsWebSearchResultLocation) RawJSON() string { return r.JSON.raw }
func (r *BetaCitationsWebSearchResultLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaClearThinking20251015EditParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaClearThinking20251015EditParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaClearThinking20251015EditKeepUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfThinkingTurns, u.OfAllThinkingTurns, u.OfAll)
}
func (u *BetaClearThinking20251015EditKeepUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaClearThinking20251015EditKeepUnionParam) asAny() any {
	if !param.IsOmitted(u.OfThinkingTurns) {
		return u.OfThinkingTurns
	} else if !param.IsOmitted(u.OfAllThinkingTurns) {
		return u.OfAllThinkingTurns
	} else if !param.IsOmitted(u.OfAll) {
		return &u.OfAll
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaClearThinking20251015EditKeepUnionParam) GetValue() *int64 {
	if vt := u.OfThinkingTurns; vt != nil {
		return &vt.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaClearThinking20251015EditKeepUnionParam) GetType() *string {
	if vt := u.OfThinkingTurns; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfAllThinkingTurns; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaClearThinking20251015EditResponse) RawJSON() string { return r.JSON.raw }
func (r *BetaClearThinking20251015EditResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaClearToolUses20250919EditParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaClearToolUses20250919EditParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaClearToolUses20250919EditClearToolInputsUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfBool, u.OfStringArray)
}
func (u *BetaClearToolUses20250919EditClearToolInputsUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaClearToolUses20250919EditClearToolInputsUnionParam) asAny() any {
	if !param.IsOmitted(u.OfBool) {
		return &u.OfBool.Value
	} else if !param.IsOmitted(u.OfStringArray) {
		return &u.OfStringArray
	}
	return nil
}

func (u BetaClearToolUses20250919EditTriggerUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfInputTokens, u.OfToolUses)
}
func (u *BetaClearToolUses20250919EditTriggerUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaClearToolUses20250919EditTriggerUnionParam) asAny() any {
	if !param.IsOmitted(u.OfInputTokens) {
		return u.OfInputTokens
	} else if !param.IsOmitted(u.OfToolUses) {
		return u.OfToolUses
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaClearToolUses20250919EditTriggerUnionParam) GetType() *string {
	if vt := u.OfInputTokens; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolUses; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaClearToolUses20250919EditTriggerUnionParam) GetValue() *int64 {
	if vt := u.OfInputTokens; vt != nil {
		return (*int64)(&vt.Value)
	} else if vt := u.OfToolUses; vt != nil {
		return (*int64)(&vt.Value)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaClearToolUses20250919EditResponse) RawJSON() string { return r.JSON.raw }
func (r *BetaClearToolUses20250919EditResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCodeExecutionOutputBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaCodeExecutionOutputBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaCodeExecutionOutputBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCodeExecutionOutputBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCodeExecutionResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaCodeExecutionResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaCodeExecutionResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCodeExecutionResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCodeExecutionTool20250522) RawJSON() string { return r.JSON.raw }
func (r *BetaCodeExecutionTool20250522) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaCodeExecutionTool20250522 to a
// BetaCodeExecutionTool20250522Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaCodeExecutionTool20250522Param.Overrides()
func (r BetaCodeExecutionTool20250522) ToParam() BetaCodeExecutionTool20250522Param {
	return param.Override[BetaCodeExecutionTool20250522Param](json.RawMessage(r.RawJSON()))
}

func (r BetaCodeExecutionTool20250522Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCodeExecutionTool20250522Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCodeExecutionTool20250825) RawJSON() string { return r.JSON.raw }
func (r *BetaCodeExecutionTool20250825) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaCodeExecutionTool20250825 to a
// BetaCodeExecutionTool20250825Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaCodeExecutionTool20250825Param.Overrides()
func (r BetaCodeExecutionTool20250825) ToParam() BetaCodeExecutionTool20250825Param {
	return param.Override[BetaCodeExecutionTool20250825Param](json.RawMessage(r.RawJSON()))
}

func (r BetaCodeExecutionTool20250825Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCodeExecutionTool20250825Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCodeExecutionTool20260120) RawJSON() string { return r.JSON.raw }
func (r *BetaCodeExecutionTool20260120) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaCodeExecutionTool20260120 to a
// BetaCodeExecutionTool20260120Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaCodeExecutionTool20260120Param.Overrides()
func (r BetaCodeExecutionTool20260120) ToParam() BetaCodeExecutionTool20260120Param {
	return param.Override[BetaCodeExecutionTool20260120Param](json.RawMessage(r.RawJSON()))
}

func (r BetaCodeExecutionTool20260120Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCodeExecutionTool20260120Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCodeExecutionTool20260521) RawJSON() string { return r.JSON.raw }
func (r *BetaCodeExecutionTool20260521) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaCodeExecutionTool20260521 to a
// BetaCodeExecutionTool20260521Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaCodeExecutionTool20260521Param.Overrides()
func (r BetaCodeExecutionTool20260521) ToParam() BetaCodeExecutionTool20260521Param {
	return param.Override[BetaCodeExecutionTool20260521Param](json.RawMessage(r.RawJSON()))
}

func (r BetaCodeExecutionTool20260521Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCodeExecutionTool20260521Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCodeExecutionToolResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaCodeExecutionToolResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaCodeExecutionToolResultBlockContentUnion) AsResponseCodeExecutionToolResultError() (v BetaCodeExecutionToolResultErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaCodeExecutionToolResultBlockContentUnion) AsResponseCodeExecutionResultBlock() (v BetaCodeExecutionResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaCodeExecutionToolResultBlockContentUnion) AsResponseEncryptedCodeExecutionResultBlock() (v BetaEncryptedCodeExecutionResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaCodeExecutionToolResultBlockContentUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaCodeExecutionToolResultBlockContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaCodeExecutionToolResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCodeExecutionToolResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaCodeExecutionToolResultBlockParamContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfError, u.OfResultBlock, u.OfRequestEncryptedCodeExecutionResultBlock)
}
func (u *BetaCodeExecutionToolResultBlockParamContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaCodeExecutionToolResultBlockParamContentUnion) asAny() any {
	if !param.IsOmitted(u.OfError) {
		return u.OfError
	} else if !param.IsOmitted(u.OfResultBlock) {
		return u.OfResultBlock
	} else if !param.IsOmitted(u.OfRequestEncryptedCodeExecutionResultBlock) {
		return u.OfRequestEncryptedCodeExecutionResultBlock
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaCodeExecutionToolResultBlockParamContentUnion) GetErrorCode() *string {
	if vt := u.OfError; vt != nil {
		return (*string)(&vt.ErrorCode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaCodeExecutionToolResultBlockParamContentUnion) GetStdout() *string {
	if vt := u.OfResultBlock; vt != nil {
		return &vt.Stdout
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaCodeExecutionToolResultBlockParamContentUnion) GetEncryptedStdout() *string {
	if vt := u.OfRequestEncryptedCodeExecutionResultBlock; vt != nil {
		return &vt.EncryptedStdout
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaCodeExecutionToolResultBlockParamContentUnion) GetType() *string {
	if vt := u.OfError; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfResultBlock; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfRequestEncryptedCodeExecutionResultBlock; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaCodeExecutionToolResultBlockParamContentUnion) GetReturnCode() *int64 {
	if vt := u.OfResultBlock; vt != nil {
		return (*int64)(&vt.ReturnCode)
	} else if vt := u.OfRequestEncryptedCodeExecutionResultBlock; vt != nil {
		return (*int64)(&vt.ReturnCode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaCodeExecutionToolResultBlockParamContentUnion) GetStderr() *string {
	if vt := u.OfResultBlock; vt != nil {
		return (*string)(&vt.Stderr)
	} else if vt := u.OfRequestEncryptedCodeExecutionResultBlock; vt != nil {
		return (*string)(&vt.Stderr)
	}
	return nil
}

// Returns a pointer to the underlying variant's Content property, if present.
func (u BetaCodeExecutionToolResultBlockParamContentUnion) GetContent() []BetaCodeExecutionOutputBlockParam {
	if vt := u.OfResultBlock; vt != nil {
		return vt.Content
	} else if vt := u.OfRequestEncryptedCodeExecutionResultBlock; vt != nil {
		return vt.Content
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaCodeExecutionToolResultErrorObject) RawJSON() string { return r.JSON.raw }
func (r *BetaCodeExecutionToolResultErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaCodeExecutionToolResultErrorParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCodeExecutionToolResultErrorParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaCompact20260112EditParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCompact20260112EditParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCompactionBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaCompactionBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaCompactionBlockToolChange is implemented by each variant of
// [BetaCompactionBlockToolChangeUnion] to add type safety for the return type of
// [BetaCompactionBlockToolChangeUnion.AsAny]
type anyBetaCompactionBlockToolChange interface {
	implBetaCompactionBlockToolChangeUnion()
}

func (BetaResponseToolAdditionBlock) implBetaCompactionBlockToolChangeUnion() {}
func (BetaResponseToolRemovalBlock) implBetaCompactionBlockToolChangeUnion()  {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaCompactionBlockToolChangeUnion.AsAny().(type) {
//	case anthropic.BetaResponseToolAdditionBlock:
//	case anthropic.BetaResponseToolRemovalBlock:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaCompactionBlockToolChangeUnion) AsAny() anyBetaCompactionBlockToolChange {
	switch u.Type {
	case "tool_addition":
		return u.AsToolAddition()
	case "tool_removal":
		return u.AsToolRemoval()
	}
	return nil
}

func (u BetaCompactionBlockToolChangeUnion) AsToolAddition() (v BetaResponseToolAdditionBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaCompactionBlockToolChangeUnion) AsToolRemoval() (v BetaResponseToolRemovalBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaCompactionBlockToolChangeUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaCompactionBlockToolChangeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaCompactionBlockToolChangeUnionTool) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaCompactionBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaCompactionBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaCompactionBlockParamToolChangeUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfToolAddition, u.OfToolRemoval)
}
func (u *BetaCompactionBlockParamToolChangeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaCompactionBlockParamToolChangeUnion) asAny() any {
	if !param.IsOmitted(u.OfToolAddition) {
		return u.OfToolAddition
	} else if !param.IsOmitted(u.OfToolRemoval) {
		return u.OfToolRemoval
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaCompactionBlockParamToolChangeUnion) GetType() *string {
	if vt := u.OfToolAddition; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolRemoval; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaCompactionBlockParamToolChangeUnion) GetTool() (res betaCompactionBlockParamToolChangeUnionTool) {
	if vt := u.OfToolAddition; vt != nil {
		res.any = vt.Tool.asAny()
	} else if vt := u.OfToolRemoval; vt != nil {
		res.any = vt.Tool.asAny()
	}
	return
}

// Can have the runtime types [*BetaToolChangeToolReferenceParam],
// [*BetaToolChangeMCPToolReferenceParam],
// [*BetaToolChangeMCPToolsetReferenceParam], [*BetaToolChangeToolDefinitionParam]
type betaCompactionBlockParamToolChangeUnionTool struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaToolChangeToolReferenceParam:
//	case *anthropic.BetaToolChangeMCPToolReferenceParam:
//	case *anthropic.BetaToolChangeMCPToolsetReferenceParam:
//	case *anthropic.BetaToolChangeToolDefinitionParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaCompactionBlockParamToolChangeUnionTool) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaCompactionBlockParamToolChangeUnionTool) GetDefinition() *BetaToolUnionParam {
	switch vt := u.any.(type) {
	case *BetaRequestToolAdditionBlockToolUnionParam:
		return vt.GetDefinition()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaCompactionBlockParamToolChangeUnionTool) GetName() *string {
	switch vt := u.any.(type) {
	case *BetaRequestToolAdditionBlockToolUnionParam:
		return vt.GetName()
	case *BetaRequestToolRemovalBlockToolUnionParam:
		return vt.GetName()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaCompactionBlockParamToolChangeUnionTool) GetType() *string {
	switch vt := u.any.(type) {
	case *BetaRequestToolAdditionBlockToolUnionParam:
		return vt.GetType()
	case *BetaRequestToolRemovalBlockToolUnionParam:
		return vt.GetType()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaCompactionBlockParamToolChangeUnionTool) GetServerName() *string {
	switch vt := u.any.(type) {
	case *BetaRequestToolAdditionBlockToolUnionParam:
		return vt.GetServerName()
	case *BetaRequestToolRemovalBlockToolUnionParam:
		return vt.GetServerName()
	}
	return nil
}

// Returns a pointer to the underlying variant's CacheControl property, if present.
func (u BetaCompactionBlockParamToolChangeUnion) GetCacheControl() *BetaCacheControlEphemeralParam {
	if vt := u.OfToolAddition; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolRemoval; vt != nil {
		return &vt.CacheControl
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaCompactionContentBlockDelta) RawJSON() string { return r.JSON.raw }
func (r *BetaCompactionContentBlockDelta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCompactionIterationUsage) RawJSON() string { return r.JSON.raw }
func (r *BetaCompactionIterationUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCompactionStopDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaCompactionStopDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerCursorPositionConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerCursorPositionConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerCursorPositionConfig to a
// BetaComputerCursorPositionConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerCursorPositionConfigParam.Overrides()
func (r BetaComputerCursorPositionConfig) ToParam() BetaComputerCursorPositionConfigParam {
	return param.Override[BetaComputerCursorPositionConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerCursorPositionConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerCursorPositionConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerCursorPositionInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerCursorPositionInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerCursorPositionToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerCursorPositionToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerDoubleClickConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerDoubleClickConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerDoubleClickConfig to a
// BetaComputerDoubleClickConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerDoubleClickConfigParam.Overrides()
func (r BetaComputerDoubleClickConfig) ToParam() BetaComputerDoubleClickConfigParam {
	return param.Override[BetaComputerDoubleClickConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerDoubleClickConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerDoubleClickConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerDoubleClickInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerDoubleClickInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerDoubleClickToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerDoubleClickToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerHoldKeyConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerHoldKeyConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerHoldKeyConfig to a
// BetaComputerHoldKeyConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerHoldKeyConfigParam.Overrides()
func (r BetaComputerHoldKeyConfig) ToParam() BetaComputerHoldKeyConfigParam {
	return param.Override[BetaComputerHoldKeyConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerHoldKeyConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerHoldKeyConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerHoldKeyInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerHoldKeyInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerHoldKeyToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerHoldKeyToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerKeyConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerKeyConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerKeyConfig to a BetaComputerKeyConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerKeyConfigParam.Overrides()
func (r BetaComputerKeyConfig) ToParam() BetaComputerKeyConfigParam {
	return param.Override[BetaComputerKeyConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerKeyConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerKeyConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerKeyInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerKeyInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerKeyToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerKeyToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerLeftClickConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerLeftClickConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerLeftClickConfig to a
// BetaComputerLeftClickConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerLeftClickConfigParam.Overrides()
func (r BetaComputerLeftClickConfig) ToParam() BetaComputerLeftClickConfigParam {
	return param.Override[BetaComputerLeftClickConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerLeftClickConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerLeftClickConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerLeftClickDragConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerLeftClickDragConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerLeftClickDragConfig to a
// BetaComputerLeftClickDragConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerLeftClickDragConfigParam.Overrides()
func (r BetaComputerLeftClickDragConfig) ToParam() BetaComputerLeftClickDragConfigParam {
	return param.Override[BetaComputerLeftClickDragConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerLeftClickDragConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerLeftClickDragConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerLeftClickDragInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerLeftClickDragInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerLeftClickDragToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerLeftClickDragToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerLeftClickInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerLeftClickInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerLeftClickToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerLeftClickToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerLeftMouseDownConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerLeftMouseDownConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerLeftMouseDownConfig to a
// BetaComputerLeftMouseDownConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerLeftMouseDownConfigParam.Overrides()
func (r BetaComputerLeftMouseDownConfig) ToParam() BetaComputerLeftMouseDownConfigParam {
	return param.Override[BetaComputerLeftMouseDownConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerLeftMouseDownConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerLeftMouseDownConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerLeftMouseDownInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerLeftMouseDownInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerLeftMouseDownToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerLeftMouseDownToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerLeftMouseUpConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerLeftMouseUpConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerLeftMouseUpConfig to a
// BetaComputerLeftMouseUpConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerLeftMouseUpConfigParam.Overrides()
func (r BetaComputerLeftMouseUpConfig) ToParam() BetaComputerLeftMouseUpConfigParam {
	return param.Override[BetaComputerLeftMouseUpConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerLeftMouseUpConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerLeftMouseUpConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerLeftMouseUpInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerLeftMouseUpInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerLeftMouseUpToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerLeftMouseUpToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerMiddleClickConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerMiddleClickConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerMiddleClickConfig to a
// BetaComputerMiddleClickConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerMiddleClickConfigParam.Overrides()
func (r BetaComputerMiddleClickConfig) ToParam() BetaComputerMiddleClickConfigParam {
	return param.Override[BetaComputerMiddleClickConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerMiddleClickConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerMiddleClickConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerMiddleClickInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerMiddleClickInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerMiddleClickToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerMiddleClickToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerMouseMoveConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerMouseMoveConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerMouseMoveConfig to a
// BetaComputerMouseMoveConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerMouseMoveConfigParam.Overrides()
func (r BetaComputerMouseMoveConfig) ToParam() BetaComputerMouseMoveConfigParam {
	return param.Override[BetaComputerMouseMoveConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerMouseMoveConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerMouseMoveConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerMouseMoveInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerMouseMoveInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerMouseMoveToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerMouseMoveToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerRightClickConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerRightClickConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerRightClickConfig to a
// BetaComputerRightClickConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerRightClickConfigParam.Overrides()
func (r BetaComputerRightClickConfig) ToParam() BetaComputerRightClickConfigParam {
	return param.Override[BetaComputerRightClickConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerRightClickConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerRightClickConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerRightClickInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerRightClickInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerRightClickToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerRightClickToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerScreenshotConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerScreenshotConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerScreenshotConfig to a
// BetaComputerScreenshotConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerScreenshotConfigParam.Overrides()
func (r BetaComputerScreenshotConfig) ToParam() BetaComputerScreenshotConfigParam {
	return param.Override[BetaComputerScreenshotConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerScreenshotConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerScreenshotConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerScreenshotInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerScreenshotInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerScreenshotToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerScreenshotToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerScrollConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerScrollConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerScrollConfig to a
// BetaComputerScrollConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerScrollConfigParam.Overrides()
func (r BetaComputerScrollConfig) ToParam() BetaComputerScrollConfigParam {
	return param.Override[BetaComputerScrollConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerScrollConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerScrollConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerScrollInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerScrollInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerScrollToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerScrollToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaComputerToolUseBlock is implemented by each variant of
// [BetaComputerToolUseBlockUnion] to add type safety for the return type of
// [BetaComputerToolUseBlockUnion.AsAny]
type anyBetaComputerToolUseBlock interface {
	implBetaComputerToolUseBlockUnion()
}

func (BetaComputerKeyToolUseBlock) implBetaComputerToolUseBlockUnion()            {}
func (BetaComputerHoldKeyToolUseBlock) implBetaComputerToolUseBlockUnion()        {}
func (BetaComputerTypeToolUseBlock) implBetaComputerToolUseBlockUnion()           {}
func (BetaComputerCursorPositionToolUseBlock) implBetaComputerToolUseBlockUnion() {}
func (BetaComputerMouseMoveToolUseBlock) implBetaComputerToolUseBlockUnion()      {}
func (BetaComputerLeftMouseDownToolUseBlock) implBetaComputerToolUseBlockUnion()  {}
func (BetaComputerLeftMouseUpToolUseBlock) implBetaComputerToolUseBlockUnion()    {}
func (BetaComputerLeftClickToolUseBlock) implBetaComputerToolUseBlockUnion()      {}
func (BetaComputerLeftClickDragToolUseBlock) implBetaComputerToolUseBlockUnion()  {}
func (BetaComputerRightClickToolUseBlock) implBetaComputerToolUseBlockUnion()     {}
func (BetaComputerMiddleClickToolUseBlock) implBetaComputerToolUseBlockUnion()    {}
func (BetaComputerDoubleClickToolUseBlock) implBetaComputerToolUseBlockUnion()    {}
func (BetaComputerTripleClickToolUseBlock) implBetaComputerToolUseBlockUnion()    {}
func (BetaComputerScrollToolUseBlock) implBetaComputerToolUseBlockUnion()         {}
func (BetaComputerWaitToolUseBlock) implBetaComputerToolUseBlockUnion()           {}
func (BetaComputerScreenshotToolUseBlock) implBetaComputerToolUseBlockUnion()     {}
func (BetaComputerZoomToolUseBlock) implBetaComputerToolUseBlockUnion()           {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaComputerToolUseBlockUnion.AsAny().(type) {
//	case anthropic.BetaComputerKeyToolUseBlock:
//	case anthropic.BetaComputerHoldKeyToolUseBlock:
//	case anthropic.BetaComputerTypeToolUseBlock:
//	case anthropic.BetaComputerCursorPositionToolUseBlock:
//	case anthropic.BetaComputerMouseMoveToolUseBlock:
//	case anthropic.BetaComputerLeftMouseDownToolUseBlock:
//	case anthropic.BetaComputerLeftMouseUpToolUseBlock:
//	case anthropic.BetaComputerLeftClickToolUseBlock:
//	case anthropic.BetaComputerLeftClickDragToolUseBlock:
//	case anthropic.BetaComputerRightClickToolUseBlock:
//	case anthropic.BetaComputerMiddleClickToolUseBlock:
//	case anthropic.BetaComputerDoubleClickToolUseBlock:
//	case anthropic.BetaComputerTripleClickToolUseBlock:
//	case anthropic.BetaComputerScrollToolUseBlock:
//	case anthropic.BetaComputerWaitToolUseBlock:
//	case anthropic.BetaComputerScreenshotToolUseBlock:
//	case anthropic.BetaComputerZoomToolUseBlock:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaComputerToolUseBlockUnion) AsAny() anyBetaComputerToolUseBlock {
	switch u.Name {
	case "key":
		return u.AsKey()
	case "hold_key":
		return u.AsHoldKey()
	case "type":
		return u.AsType()
	case "cursor_position":
		return u.AsCursorPosition()
	case "mouse_move":
		return u.AsMouseMove()
	case "left_mouse_down":
		return u.AsLeftMouseDown()
	case "left_mouse_up":
		return u.AsLeftMouseUp()
	case "left_click":
		return u.AsLeftClick()
	case "left_click_drag":
		return u.AsLeftClickDrag()
	case "right_click":
		return u.AsRightClick()
	case "middle_click":
		return u.AsMiddleClick()
	case "double_click":
		return u.AsDoubleClick()
	case "triple_click":
		return u.AsTripleClick()
	case "scroll":
		return u.AsScroll()
	case "wait":
		return u.AsWait()
	case "screenshot":
		return u.AsScreenshot()
	case "zoom":
		return u.AsZoom()
	}
	return nil
}

func (u BetaComputerToolUseBlockUnion) AsKey() (v BetaComputerKeyToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsHoldKey() (v BetaComputerHoldKeyToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsType() (v BetaComputerTypeToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsCursorPosition() (v BetaComputerCursorPositionToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsMouseMove() (v BetaComputerMouseMoveToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsLeftMouseDown() (v BetaComputerLeftMouseDownToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsLeftMouseUp() (v BetaComputerLeftMouseUpToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsLeftClick() (v BetaComputerLeftClickToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsLeftClickDrag() (v BetaComputerLeftClickDragToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsRightClick() (v BetaComputerRightClickToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsMiddleClick() (v BetaComputerMiddleClickToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsDoubleClick() (v BetaComputerDoubleClickToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsTripleClick() (v BetaComputerTripleClickToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsScroll() (v BetaComputerScrollToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsWait() (v BetaComputerWaitToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsScreenshot() (v BetaComputerScreenshotToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaComputerToolUseBlockUnion) AsZoom() (v BetaComputerZoomToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaComputerToolUseBlockUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaComputerToolUseBlockUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaComputerToolUseBlockUnionInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerToolset20260801) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerToolset20260801) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerToolset20260801 to a
// BetaComputerToolset20260801Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerToolset20260801Param.Overrides()
func (r BetaComputerToolset20260801) ToParam() BetaComputerToolset20260801Param {
	return param.Override[BetaComputerToolset20260801Param](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerToolset20260801Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerToolset20260801Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerToolsetConfigs) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerToolsetConfigs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerToolsetConfigs to a
// BetaComputerToolsetConfigsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerToolsetConfigsParam.Overrides()
func (r BetaComputerToolsetConfigs) ToParam() BetaComputerToolsetConfigsParam {
	return param.Override[BetaComputerToolsetConfigsParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerToolsetConfigsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerToolsetConfigsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerTripleClickConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerTripleClickConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerTripleClickConfig to a
// BetaComputerTripleClickConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerTripleClickConfigParam.Overrides()
func (r BetaComputerTripleClickConfig) ToParam() BetaComputerTripleClickConfigParam {
	return param.Override[BetaComputerTripleClickConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerTripleClickConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerTripleClickConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerTripleClickInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerTripleClickInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerTripleClickToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerTripleClickToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerTypeConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerTypeConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerTypeConfig to a BetaComputerTypeConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerTypeConfigParam.Overrides()
func (r BetaComputerTypeConfig) ToParam() BetaComputerTypeConfigParam {
	return param.Override[BetaComputerTypeConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerTypeConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerTypeConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerTypeInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerTypeInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerTypeToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerTypeToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerWaitConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerWaitConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerWaitConfig to a BetaComputerWaitConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerWaitConfigParam.Overrides()
func (r BetaComputerWaitConfig) ToParam() BetaComputerWaitConfigParam {
	return param.Override[BetaComputerWaitConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerWaitConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerWaitConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerWaitInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerWaitInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerWaitToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerWaitToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerZoomConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerZoomConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaComputerZoomConfig to a BetaComputerZoomConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaComputerZoomConfigParam.Overrides()
func (r BetaComputerZoomConfig) ToParam() BetaComputerZoomConfigParam {
	return param.Override[BetaComputerZoomConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaComputerZoomConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaComputerZoomConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerZoomInput) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerZoomInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaComputerZoomToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaComputerZoomToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaContainer) RawJSON() string { return r.JSON.raw }
func (r *BetaContainer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaContainerParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaContainerParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaContainerSkill) RawJSON() string { return r.JSON.raw }
func (r *BetaContainerSkill) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaContainerUploadBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaContainerUploadBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaContainerUploadBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaContainerUploadBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaContentBlock is implemented by each variant of [BetaContentBlockUnion] to
// add type safety for the return type of [BetaContentBlockUnion.AsAny]
type anyBetaContentBlock interface {
	implBetaContentBlockUnion()
	toParamUnion() BetaContentBlockParamUnion
}

func (BetaTextBlock) implBetaContentBlockUnion()                              {}
func (BetaThinkingBlock) implBetaContentBlockUnion()                          {}
func (BetaRedactedThinkingBlock) implBetaContentBlockUnion()                  {}
func (BetaToolUseBlock) implBetaContentBlockUnion()                           {}
func (BetaServerToolUseBlock) implBetaContentBlockUnion()                     {}
func (BetaWebSearchToolResultBlock) implBetaContentBlockUnion()               {}
func (BetaWebFetchToolResultBlock) implBetaContentBlockUnion()                {}
func (BetaAdvisorToolResultBlock) implBetaContentBlockUnion()                 {}
func (BetaCodeExecutionToolResultBlock) implBetaContentBlockUnion()           {}
func (BetaBashCodeExecutionToolResultBlock) implBetaContentBlockUnion()       {}
func (BetaTextEditorCodeExecutionToolResultBlock) implBetaContentBlockUnion() {}
func (BetaToolSearchToolResultBlock) implBetaContentBlockUnion()              {}
func (BetaMCPToolUseBlock) implBetaContentBlockUnion()                        {}
func (BetaMCPToolResultBlock) implBetaContentBlockUnion()                     {}
func (BetaContainerUploadBlock) implBetaContentBlockUnion()                   {}
func (BetaCompactionBlock) implBetaContentBlockUnion()                        {}
func (BetaFallbackBlock) implBetaContentBlockUnion()                          {}
func (BetaMCPToolListingBlock) implBetaContentBlockUnion()                    {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaContentBlockUnion.AsAny().(type) {
//	case anthropic.BetaTextBlock:
//	case anthropic.BetaThinkingBlock:
//	case anthropic.BetaRedactedThinkingBlock:
//	case anthropic.BetaToolUseBlock:
//	case anthropic.BetaServerToolUseBlock:
//	case anthropic.BetaWebSearchToolResultBlock:
//	case anthropic.BetaWebFetchToolResultBlock:
//	case anthropic.BetaAdvisorToolResultBlock:
//	case anthropic.BetaCodeExecutionToolResultBlock:
//	case anthropic.BetaBashCodeExecutionToolResultBlock:
//	case anthropic.BetaTextEditorCodeExecutionToolResultBlock:
//	case anthropic.BetaToolSearchToolResultBlock:
//	case anthropic.BetaMCPToolUseBlock:
//	case anthropic.BetaMCPToolResultBlock:
//	case anthropic.BetaContainerUploadBlock:
//	case anthropic.BetaCompactionBlock:
//	case anthropic.BetaFallbackBlock:
//	case anthropic.BetaMCPToolListingBlock:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaContentBlockUnion) AsAny() anyBetaContentBlock {
	switch u.Type {
	case "text":
		return u.AsText()
	case "thinking":
		return u.AsThinking()
	case "redacted_thinking":
		return u.AsRedactedThinking()
	case "tool_use":
		return u.AsToolUse()
	case "server_tool_use":
		return u.AsServerToolUse()
	case "web_search_tool_result":
		return u.AsWebSearchToolResult()
	case "web_fetch_tool_result":
		return u.AsWebFetchToolResult()
	case "advisor_tool_result":
		return u.AsAdvisorToolResult()
	case "code_execution_tool_result":
		return u.AsCodeExecutionToolResult()
	case "bash_code_execution_tool_result":
		return u.AsBashCodeExecutionToolResult()
	case "text_editor_code_execution_tool_result":
		return u.AsTextEditorCodeExecutionToolResult()
	case "tool_search_tool_result":
		return u.AsToolSearchToolResult()
	case "mcp_tool_use":
		return u.AsMCPToolUse()
	case "mcp_tool_result":
		return u.AsMCPToolResult()
	case "container_upload":
		return u.AsContainerUpload()
	case "compaction":
		return u.AsCompaction()
	case "fallback":
		return u.AsFallback()
	case "mcp_tool_listing":
		return u.AsMCPToolListing()
	}
	return nil
}

func (u BetaContentBlockUnion) AsText() (v BetaTextBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsThinking() (v BetaThinkingBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsRedactedThinking() (v BetaRedactedThinkingBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsToolUse() (v BetaToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsServerToolUse() (v BetaServerToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsWebSearchToolResult() (v BetaWebSearchToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsWebFetchToolResult() (v BetaWebFetchToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsAdvisorToolResult() (v BetaAdvisorToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsCodeExecutionToolResult() (v BetaCodeExecutionToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsBashCodeExecutionToolResult() (v BetaBashCodeExecutionToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsTextEditorCodeExecutionToolResult() (v BetaTextEditorCodeExecutionToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsToolSearchToolResult() (v BetaToolSearchToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsMCPToolUse() (v BetaMCPToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsMCPToolResult() (v BetaMCPToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsContainerUpload() (v BetaContainerUploadBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsCompaction() (v BetaCompactionBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsFallback() (v BetaFallbackBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContentBlockUnion) AsMCPToolListing() (v BetaMCPToolListingBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaContentBlockUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaContentBlockUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaContentBlockUnionCaller) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaContentBlockUnionContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaContentBlockUnionContentContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaContentBlockParamUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfText,
		u.OfImage,
		u.OfDocument,
		u.OfSearchResult,
		u.OfThinking,
		u.OfRedactedThinking,
		u.OfToolUse,
		u.OfToolResult,
		u.OfServerToolUse,
		u.OfWebSearchToolResult,
		u.OfWebFetchToolResult,
		u.OfAdvisorToolResult,
		u.OfCodeExecutionToolResult,
		u.OfBashCodeExecutionToolResult,
		u.OfTextEditorCodeExecutionToolResult,
		u.OfToolSearchToolResult,
		u.OfMCPToolUse,
		u.OfMCPToolResult,
		u.OfContainerUpload,
		u.OfCompaction,
		u.OfToolAddition,
		u.OfToolRemoval,
		u.OfMCPToolListing,
		u.OfFallback)
}
func (u *BetaContentBlockParamUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaContentBlockParamUnion) asAny() any {
	if !param.IsOmitted(u.OfText) {
		return u.OfText
	} else if !param.IsOmitted(u.OfImage) {
		return u.OfImage
	} else if !param.IsOmitted(u.OfDocument) {
		return u.OfDocument
	} else if !param.IsOmitted(u.OfSearchResult) {
		return u.OfSearchResult
	} else if !param.IsOmitted(u.OfThinking) {
		return u.OfThinking
	} else if !param.IsOmitted(u.OfRedactedThinking) {
		return u.OfRedactedThinking
	} else if !param.IsOmitted(u.OfToolUse) {
		return u.OfToolUse
	} else if !param.IsOmitted(u.OfToolResult) {
		return u.OfToolResult
	} else if !param.IsOmitted(u.OfServerToolUse) {
		return u.OfServerToolUse
	} else if !param.IsOmitted(u.OfWebSearchToolResult) {
		return u.OfWebSearchToolResult
	} else if !param.IsOmitted(u.OfWebFetchToolResult) {
		return u.OfWebFetchToolResult
	} else if !param.IsOmitted(u.OfAdvisorToolResult) {
		return u.OfAdvisorToolResult
	} else if !param.IsOmitted(u.OfCodeExecutionToolResult) {
		return u.OfCodeExecutionToolResult
	} else if !param.IsOmitted(u.OfBashCodeExecutionToolResult) {
		return u.OfBashCodeExecutionToolResult
	} else if !param.IsOmitted(u.OfTextEditorCodeExecutionToolResult) {
		return u.OfTextEditorCodeExecutionToolResult
	} else if !param.IsOmitted(u.OfToolSearchToolResult) {
		return u.OfToolSearchToolResult
	} else if !param.IsOmitted(u.OfMCPToolUse) {
		return u.OfMCPToolUse
	} else if !param.IsOmitted(u.OfMCPToolResult) {
		return u.OfMCPToolResult
	} else if !param.IsOmitted(u.OfContainerUpload) {
		return u.OfContainerUpload
	} else if !param.IsOmitted(u.OfCompaction) {
		return u.OfCompaction
	} else if !param.IsOmitted(u.OfToolAddition) {
		return u.OfToolAddition
	} else if !param.IsOmitted(u.OfToolRemoval) {
		return u.OfToolRemoval
	} else if !param.IsOmitted(u.OfMCPToolListing) {
		return u.OfMCPToolListing
	} else if !param.IsOmitted(u.OfFallback) {
		return u.OfFallback
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetText() *string {
	if vt := u.OfText; vt != nil {
		return &vt.Text
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetTransformations() *BetaImageTransformationsParam {
	if vt := u.OfImage; vt != nil {
		return &vt.Transformations
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetContext() *string {
	if vt := u.OfDocument; vt != nil && vt.Context.Valid() {
		return &vt.Context.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetThinking() *string {
	if vt := u.OfThinking; vt != nil {
		return &vt.Thinking
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetData() *string {
	if vt := u.OfRedactedThinking; vt != nil {
		return &vt.Data
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetStatus() *string {
	if vt := u.OfToolResult; vt != nil {
		return (*string)(&vt.Status)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetServerName() *string {
	if vt := u.OfMCPToolUse; vt != nil {
		return &vt.ServerName
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetFileID() *string {
	if vt := u.OfContainerUpload; vt != nil {
		return &vt.FileID
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetEncryptedContent() *string {
	if vt := u.OfCompaction; vt != nil && vt.EncryptedContent.Valid() {
		return &vt.EncryptedContent.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetToolChanges() []BetaCompactionBlockParamToolChangeUnion {
	if vt := u.OfCompaction; vt != nil {
		return vt.ToolChanges
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetMCPServerName() *string {
	if vt := u.OfMCPToolListing; vt != nil {
		return &vt.MCPServerName
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetTools() []BetaMCPToolParam {
	if vt := u.OfMCPToolListing; vt != nil {
		return vt.Tools
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetFrom() *BetaFallbackInfoParam {
	if vt := u.OfFallback; vt != nil {
		return &vt.From
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetTo() *BetaFallbackInfoParam {
	if vt := u.OfFallback; vt != nil {
		return &vt.To
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetTrigger() *any {
	if vt := u.OfFallback; vt != nil {
		return &vt.Trigger
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetType() *string {
	if vt := u.OfText; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfImage; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfDocument; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfSearchResult; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfThinking; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfRedactedThinking; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolUse; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolResult; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfServerToolUse; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebSearchToolResult; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebFetchToolResult; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfAdvisorToolResult; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecutionToolResult; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfBashCodeExecutionToolResult; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfTextEditorCodeExecutionToolResult; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolSearchToolResult; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfMCPToolUse; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfMCPToolResult; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfContainerUpload; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCompaction; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolAddition; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolRemoval; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfMCPToolListing; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfFallback; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetTitle() *string {
	if vt := u.OfDocument; vt != nil && vt.Title.Valid() {
		return &vt.Title.Value
	} else if vt := u.OfSearchResult; vt != nil {
		return (*string)(&vt.Title)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetSignature() *string {
	if vt := u.OfThinking; vt != nil {
		return (*string)(&vt.Signature)
	} else if vt := u.OfCompaction; vt != nil && vt.Signature.Valid() {
		return &vt.Signature.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetID() *string {
	if vt := u.OfToolUse; vt != nil {
		return (*string)(&vt.ID)
	} else if vt := u.OfServerToolUse; vt != nil {
		return (*string)(&vt.ID)
	} else if vt := u.OfMCPToolUse; vt != nil {
		return (*string)(&vt.ID)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetName() *string {
	if vt := u.OfToolUse; vt != nil {
		return (*string)(&vt.Name)
	} else if vt := u.OfServerToolUse; vt != nil {
		return (*string)(&vt.Name)
	} else if vt := u.OfMCPToolUse; vt != nil {
		return (*string)(&vt.Name)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetToolsetName() *string {
	if vt := u.OfToolUse; vt != nil && vt.ToolsetName.Valid() {
		return &vt.ToolsetName.Value
	} else if vt := u.OfToolResult; vt != nil && vt.ToolsetName.Valid() {
		return &vt.ToolsetName.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetToolUseID() *string {
	if vt := u.OfToolResult; vt != nil {
		return (*string)(&vt.ToolUseID)
	} else if vt := u.OfWebSearchToolResult; vt != nil {
		return (*string)(&vt.ToolUseID)
	} else if vt := u.OfWebFetchToolResult; vt != nil {
		return (*string)(&vt.ToolUseID)
	} else if vt := u.OfAdvisorToolResult; vt != nil {
		return (*string)(&vt.ToolUseID)
	} else if vt := u.OfCodeExecutionToolResult; vt != nil {
		return (*string)(&vt.ToolUseID)
	} else if vt := u.OfBashCodeExecutionToolResult; vt != nil {
		return (*string)(&vt.ToolUseID)
	} else if vt := u.OfTextEditorCodeExecutionToolResult; vt != nil {
		return (*string)(&vt.ToolUseID)
	} else if vt := u.OfToolSearchToolResult; vt != nil {
		return (*string)(&vt.ToolUseID)
	} else if vt := u.OfMCPToolResult; vt != nil {
		return (*string)(&vt.ToolUseID)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContentBlockParamUnion) GetIsError() *bool {
	if vt := u.OfToolResult; vt != nil && vt.IsError.Valid() {
		return &vt.IsError.Value
	} else if vt := u.OfMCPToolResult; vt != nil && vt.IsError.Valid() {
		return &vt.IsError.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's CacheControl property, if present.
func (u BetaContentBlockParamUnion) GetCacheControl() *BetaCacheControlEphemeralParam {
	if vt := u.OfText; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfImage; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfDocument; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfSearchResult; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolUse; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolResult; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfServerToolUse; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebSearchToolResult; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebFetchToolResult; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfAdvisorToolResult; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfCodeExecutionToolResult; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfBashCodeExecutionToolResult; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfTextEditorCodeExecutionToolResult; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolSearchToolResult; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfMCPToolUse; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfMCPToolResult; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfContainerUpload; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfCompaction; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolAddition; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolRemoval; vt != nil {
		return &vt.CacheControl
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaContentBlockParamUnion) GetCitations() (res betaContentBlockParamUnionCitations) {
	if vt := u.OfText; vt != nil {
		res.any = &vt.Citations
	} else if vt := u.OfDocument; vt != nil {
		res.any = &vt.Citations
	} else if vt := u.OfSearchResult; vt != nil {
		res.any = &vt.Citations
	}
	return
}

// Can have the runtime types [*[]BetaTextCitationParamUnion],
// [*BetaCitationsConfigParam]
type betaContentBlockParamUnionCitations struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *[]anthropic.BetaTextCitationParamUnion:
//	case *anthropic.BetaCitationsConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaContentBlockParamUnionCitations) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionCitations) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaCitationsConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaContentBlockParamUnion) GetSource() (res betaContentBlockParamUnionSource) {
	if vt := u.OfImage; vt != nil {
		res.any = vt.Source.asAny()
	} else if vt := u.OfDocument; vt != nil {
		res.any = vt.Source.asAny()
	} else if vt := u.OfSearchResult; vt != nil {
		res.any = &vt.Source
	}
	return
}

// Can have the runtime types [*BetaBase64ImageSourceParam],
// [*BetaURLImageSourceParam], [*BetaFileImageSourceParam],
// [*BetaBase64PDFSourceParam], [*BetaPlainTextSourceParam],
// [*BetaContentBlockSourceParam], [*BetaURLPDFSourceParam],
// [*BetaFileDocumentSourceParam], [*string]
type betaContentBlockParamUnionSource struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBase64ImageSourceParam:
//	case *anthropic.BetaURLImageSourceParam:
//	case *anthropic.BetaFileImageSourceParam:
//	case *anthropic.BetaBase64PDFSourceParam:
//	case *anthropic.BetaPlainTextSourceParam:
//	case *anthropic.BetaContentBlockSourceParam:
//	case *anthropic.BetaURLPDFSourceParam:
//	case *anthropic.BetaFileDocumentSourceParam:
//	case *string:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaContentBlockParamUnionSource) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionSource) GetContent() *BetaContentBlockSourceContentUnionParam {
	switch vt := u.any.(type) {
	case *BetaRequestDocumentBlockSourceUnionParam:
		return vt.GetContent()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionSource) GetData() *string {
	switch vt := u.any.(type) {
	case *BetaImageBlockParamSourceUnion:
		return vt.GetData()
	case *BetaRequestDocumentBlockSourceUnionParam:
		return vt.GetData()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionSource) GetMediaType() *string {
	switch vt := u.any.(type) {
	case *BetaImageBlockParamSourceUnion:
		return vt.GetMediaType()
	case *BetaRequestDocumentBlockSourceUnionParam:
		return vt.GetMediaType()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionSource) GetType() *string {
	switch vt := u.any.(type) {
	case *BetaImageBlockParamSourceUnion:
		return vt.GetType()
	case *BetaRequestDocumentBlockSourceUnionParam:
		return vt.GetType()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionSource) GetURL() *string {
	switch vt := u.any.(type) {
	case *BetaImageBlockParamSourceUnion:
		return vt.GetURL()
	case *BetaRequestDocumentBlockSourceUnionParam:
		return vt.GetURL()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionSource) GetFileID() *string {
	switch vt := u.any.(type) {
	case *BetaImageBlockParamSourceUnion:
		return vt.GetFileID()
	case *BetaRequestDocumentBlockSourceUnionParam:
		return vt.GetFileID()
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaContentBlockParamUnion) GetContent() (res betaContentBlockParamUnionContent) {
	if vt := u.OfSearchResult; vt != nil {
		res.any = &vt.Content
	} else if vt := u.OfToolResult; vt != nil {
		res.any = &vt.Content
	} else if vt := u.OfWebSearchToolResult; vt != nil {
		res.any = vt.Content.asAny()
	} else if vt := u.OfWebFetchToolResult; vt != nil {
		res.any = vt.Content.asAny()
	} else if vt := u.OfAdvisorToolResult; vt != nil {
		res.any = vt.Content.asAny()
	} else if vt := u.OfCodeExecutionToolResult; vt != nil {
		res.any = vt.Content.asAny()
	} else if vt := u.OfBashCodeExecutionToolResult; vt != nil {
		res.any = vt.Content.asAny()
	} else if vt := u.OfTextEditorCodeExecutionToolResult; vt != nil {
		res.any = vt.Content.asAny()
	} else if vt := u.OfToolSearchToolResult; vt != nil {
		res.any = vt.Content.asAny()
	} else if vt := u.OfMCPToolResult; vt != nil {
		res.any = vt.Content.asAny()
	} else if vt := u.OfCompaction; vt != nil && vt.Content.Valid() {
		res.any = &vt.Content.Value
	}
	return
}

// Can have the runtime types [*[]BetaTextBlockParam],
// [*[]BetaToolResultBlockParamContentUnion], [*[]BetaWebSearchResultBlockParam],
// [*BetaWebFetchToolResultErrorBlockParam], [*BetaWebFetchBlockParam],
// [*BetaAdvisorToolResultErrorParam], [*BetaAdvisorResultBlockParam],
// [*BetaAdvisorRedactedResultBlockParam],
// [*BetaCodeExecutionToolResultErrorParam], [*BetaCodeExecutionResultBlockParam],
// [*BetaEncryptedCodeExecutionResultBlockParam],
// [*BetaBashCodeExecutionToolResultErrorParam],
// [*BetaBashCodeExecutionResultBlockParam],
// [*BetaTextEditorCodeExecutionToolResultErrorParam],
// [*BetaTextEditorCodeExecutionViewResultBlockParam],
// [*BetaTextEditorCodeExecutionCreateResultBlockParam],
// [*BetaTextEditorCodeExecutionStrReplaceResultBlockParam],
// [*BetaToolSearchToolResultErrorParam],
// [*BetaToolSearchToolSearchResultBlockParam], [*string],
// [*[]BetaMCPToolResultContentParamUnion]
type betaContentBlockParamUnionContent struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *[]anthropic.BetaTextBlockParam:
//	case *[]anthropic.BetaToolResultBlockParamContentUnion:
//	case *[]anthropic.BetaWebSearchResultBlockParam:
//	case *anthropic.BetaWebFetchToolResultErrorBlockParam:
//	case *anthropic.BetaWebFetchBlockParam:
//	case *anthropic.BetaAdvisorToolResultErrorParam:
//	case *anthropic.BetaAdvisorResultBlockParam:
//	case *anthropic.BetaAdvisorRedactedResultBlockParam:
//	case *anthropic.BetaCodeExecutionToolResultErrorParam:
//	case *anthropic.BetaCodeExecutionResultBlockParam:
//	case *anthropic.BetaEncryptedCodeExecutionResultBlockParam:
//	case *anthropic.BetaBashCodeExecutionToolResultErrorParam:
//	case *anthropic.BetaBashCodeExecutionResultBlockParam:
//	case *anthropic.BetaTextEditorCodeExecutionToolResultErrorParam:
//	case *anthropic.BetaTextEditorCodeExecutionViewResultBlockParam:
//	case *anthropic.BetaTextEditorCodeExecutionCreateResultBlockParam:
//	case *anthropic.BetaTextEditorCodeExecutionStrReplaceResultBlockParam:
//	case *anthropic.BetaToolSearchToolResultErrorParam:
//	case *anthropic.BetaToolSearchToolSearchResultBlockParam:
//	case *string:
//	case *[]anthropic.BetaMCPToolResultContentParamUnion:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaContentBlockParamUnionContent) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetURL() *string {
	switch vt := u.any.(type) {
	case *BetaWebFetchToolResultBlockParamContentUnion:
		return vt.GetURL()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetRetrievedAt() *string {
	switch vt := u.any.(type) {
	case *BetaWebFetchToolResultBlockParamContentUnion:
		return vt.GetRetrievedAt()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetText() *string {
	switch vt := u.any.(type) {
	case *BetaAdvisorToolResultBlockParamContentUnion:
		return vt.GetText()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetEncryptedContent() *string {
	switch vt := u.any.(type) {
	case *BetaAdvisorToolResultBlockParamContentUnion:
		return vt.GetEncryptedContent()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetEncryptedStdout() *string {
	switch vt := u.any.(type) {
	case *BetaCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetEncryptedStdout()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetFileType() *string {
	switch vt := u.any.(type) {
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetFileType()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetNumLines() *int64 {
	switch vt := u.any.(type) {
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetNumLines()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetStartLine() *int64 {
	switch vt := u.any.(type) {
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetStartLine()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetTotalLines() *int64 {
	switch vt := u.any.(type) {
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetTotalLines()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetIsFileUpdate() *bool {
	switch vt := u.any.(type) {
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetIsFileUpdate()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetLines() []string {
	switch vt := u.any.(type) {
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetLines()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetNewLines() *int64 {
	switch vt := u.any.(type) {
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetNewLines()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetNewStart() *int64 {
	switch vt := u.any.(type) {
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetNewStart()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetOldLines() *int64 {
	switch vt := u.any.(type) {
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetOldLines()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetOldStart() *int64 {
	switch vt := u.any.(type) {
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetOldStart()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetToolReferences() []BetaToolReferenceBlockParam {
	switch vt := u.any.(type) {
	case *BetaToolSearchToolResultBlockParamContentUnion:
		return vt.GetToolReferences()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetErrorCode() *string {
	switch vt := u.any.(type) {
	case *BetaWebSearchToolResultBlockParamContentUnion:
		if vt.OfError != nil {
			return (*string)(&vt.OfError.ErrorCode)
		}
	case *BetaWebFetchToolResultBlockParamContentUnion:
		return vt.GetErrorCode()
	case *BetaAdvisorToolResultBlockParamContentUnion:
		return vt.GetErrorCode()
	case *BetaCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetErrorCode()
	case *BetaBashCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetErrorCode()
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetErrorCode()
	case *BetaToolSearchToolResultBlockParamContentUnion:
		return vt.GetErrorCode()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetType() *string {
	switch vt := u.any.(type) {
	case *BetaWebSearchToolResultBlockParamContentUnion:
		if vt.OfError != nil {
			return paramutil.AddrOrDefault(vt.OfError.Type)
		}
	case *BetaWebFetchToolResultBlockParamContentUnion:
		return vt.GetType()
	case *BetaAdvisorToolResultBlockParamContentUnion:
		return vt.GetType()
	case *BetaCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetType()
	case *BetaBashCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetType()
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetType()
	case *BetaToolSearchToolResultBlockParamContentUnion:
		return vt.GetType()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetStopReason() *string {
	switch vt := u.any.(type) {
	case *BetaAdvisorToolResultBlockParamContentUnion:
		return vt.GetStopReason()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetReturnCode() *int64 {
	switch vt := u.any.(type) {
	case *BetaCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetReturnCode()
	case *BetaBashCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetReturnCode()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetStderr() *string {
	switch vt := u.any.(type) {
	case *BetaCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetStderr()
	case *BetaBashCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetStderr()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetStdout() *string {
	switch vt := u.any.(type) {
	case *BetaCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetStdout()
	case *BetaBashCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetStdout()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionContent) GetErrorMessage() *string {
	switch vt := u.any.(type) {
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		return vt.GetErrorMessage()
	case *BetaToolSearchToolResultBlockParamContentUnion:
		return vt.GetErrorMessage()
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaContentBlockParamUnionContent) GetContent() (res betaContentBlockParamUnionContentContent) {
	switch vt := u.any.(type) {
	case *BetaWebFetchToolResultBlockParamContentUnion:
		res.any = vt.GetContent()
	case *BetaCodeExecutionToolResultBlockParamContentUnion:
		res.any = vt.GetContent()
	case *BetaBashCodeExecutionToolResultBlockParamContentUnion:
		res.any = vt.GetContent()
	case *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion:
		res.any = vt.GetContent()
	}
	return res
}

// Can have the runtime types [*BetaRequestDocumentBlockParam],
// [*[]BetaCodeExecutionOutputBlockParam],
// [*[]BetaBashCodeExecutionOutputBlockParam], [*string]
type betaContentBlockParamUnionContentContent struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaRequestDocumentBlockParam:
//	case *[]anthropic.BetaCodeExecutionOutputBlockParam:
//	case *[]anthropic.BetaBashCodeExecutionOutputBlockParam:
//	case *string:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaContentBlockParamUnionContentContent) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's Input property, if present.
func (u BetaContentBlockParamUnion) GetInput() *any {
	if vt := u.OfToolUse; vt != nil {
		return &vt.Input
	} else if vt := u.OfServerToolUse; vt != nil {
		return &vt.Input
	} else if vt := u.OfMCPToolUse; vt != nil {
		return &vt.Input
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaContentBlockParamUnion) GetCaller() (res betaContentBlockParamUnionCaller) {
	if vt := u.OfToolUse; vt != nil {
		res.any = vt.Caller.asAny()
	} else if vt := u.OfServerToolUse; vt != nil {
		res.any = vt.Caller.asAny()
	} else if vt := u.OfWebSearchToolResult; vt != nil {
		res.any = vt.Caller.asAny()
	} else if vt := u.OfWebFetchToolResult; vt != nil {
		res.any = vt.Caller.asAny()
	}
	return
}

// Can have the runtime types [*BetaDirectCallerParam],
// [*BetaServerToolCallerParam], [*BetaServerToolCaller20260120Param]
type betaContentBlockParamUnionCaller struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaDirectCallerParam:
//	case *anthropic.BetaServerToolCallerParam:
//	case *anthropic.BetaServerToolCaller20260120Param:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaContentBlockParamUnionCaller) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionCaller) GetType() *string {
	switch vt := u.any.(type) {
	case *BetaToolUseBlockParamCallerUnion:
		return vt.GetType()
	case *BetaServerToolUseBlockParamCallerUnion:
		return vt.GetType()
	case *BetaWebSearchToolResultBlockParamCallerUnion:
		return vt.GetType()
	case *BetaWebFetchToolResultBlockParamCallerUnion:
		return vt.GetType()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionCaller) GetToolID() *string {
	switch vt := u.any.(type) {
	case *BetaToolUseBlockParamCallerUnion:
		return vt.GetToolID()
	case *BetaServerToolUseBlockParamCallerUnion:
		return vt.GetToolID()
	case *BetaWebSearchToolResultBlockParamCallerUnion:
		return vt.GetToolID()
	case *BetaWebFetchToolResultBlockParamCallerUnion:
		return vt.GetToolID()
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaContentBlockParamUnion) GetTool() (res betaContentBlockParamUnionTool) {
	if vt := u.OfToolAddition; vt != nil {
		res.any = vt.Tool.asAny()
	} else if vt := u.OfToolRemoval; vt != nil {
		res.any = vt.Tool.asAny()
	}
	return
}

// Can have the runtime types [*BetaToolChangeToolReferenceParam],
// [*BetaToolChangeMCPToolReferenceParam],
// [*BetaToolChangeMCPToolsetReferenceParam], [*BetaToolChangeToolDefinitionParam]
type betaContentBlockParamUnionTool struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaToolChangeToolReferenceParam:
//	case *anthropic.BetaToolChangeMCPToolReferenceParam:
//	case *anthropic.BetaToolChangeMCPToolsetReferenceParam:
//	case *anthropic.BetaToolChangeToolDefinitionParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaContentBlockParamUnionTool) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionTool) GetDefinition() *BetaToolUnionParam {
	switch vt := u.any.(type) {
	case *BetaRequestToolAdditionBlockToolUnionParam:
		return vt.GetDefinition()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionTool) GetName() *string {
	switch vt := u.any.(type) {
	case *BetaRequestToolAdditionBlockToolUnionParam:
		return vt.GetName()
	case *BetaRequestToolRemovalBlockToolUnionParam:
		return vt.GetName()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionTool) GetType() *string {
	switch vt := u.any.(type) {
	case *BetaRequestToolAdditionBlockToolUnionParam:
		return vt.GetType()
	case *BetaRequestToolRemovalBlockToolUnionParam:
		return vt.GetType()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContentBlockParamUnionTool) GetServerName() *string {
	switch vt := u.any.(type) {
	case *BetaRequestToolAdditionBlockToolUnionParam:
		return vt.GetServerName()
	case *BetaRequestToolRemovalBlockToolUnionParam:
		return vt.GetServerName()
	}
	return nil
}

func (r BetaContentBlockSourceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaContentBlockSourceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaContentBlockSourceContentUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfString, u.OfBetaContentBlockSourceContent)
}
func (u *BetaContentBlockSourceContentUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaContentBlockSourceContentUnionParam) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfBetaContentBlockSourceContent) {
		return &u.OfBetaContentBlockSourceContent
	}
	return nil
}

func (r BetaContextManagementConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaContextManagementConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaContextManagementConfigEditUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfClearToolUses20250919, u.OfClearThinking20251015, u.OfCompact20260112)
}
func (u *BetaContextManagementConfigEditUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaContextManagementConfigEditUnionParam) asAny() any {
	if !param.IsOmitted(u.OfClearToolUses20250919) {
		return u.OfClearToolUses20250919
	} else if !param.IsOmitted(u.OfClearThinking20251015) {
		return u.OfClearThinking20251015
	} else if !param.IsOmitted(u.OfCompact20260112) {
		return u.OfCompact20260112
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContextManagementConfigEditUnionParam) GetClearAtLeast() *BetaInputTokensClearAtLeastParam {
	if vt := u.OfClearToolUses20250919; vt != nil {
		return &vt.ClearAtLeast
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContextManagementConfigEditUnionParam) GetClearToolInputs() *BetaClearToolUses20250919EditClearToolInputsUnionParam {
	if vt := u.OfClearToolUses20250919; vt != nil {
		return &vt.ClearToolInputs
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContextManagementConfigEditUnionParam) GetExcludeTools() []string {
	if vt := u.OfClearToolUses20250919; vt != nil {
		return vt.ExcludeTools
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContextManagementConfigEditUnionParam) GetInstructions() *string {
	if vt := u.OfCompact20260112; vt != nil && vt.Instructions.Valid() {
		return &vt.Instructions.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContextManagementConfigEditUnionParam) GetPauseAfterCompaction() *bool {
	if vt := u.OfCompact20260112; vt != nil && vt.PauseAfterCompaction.Valid() {
		return &vt.PauseAfterCompaction.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaContextManagementConfigEditUnionParam) GetType() *string {
	if vt := u.OfClearToolUses20250919; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfClearThinking20251015; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCompact20260112; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaContextManagementConfigEditUnionParam) GetKeep() (res betaContextManagementConfigEditUnionParamKeep) {
	if vt := u.OfClearToolUses20250919; vt != nil {
		res.any = &vt.Keep
	} else if vt := u.OfClearThinking20251015; vt != nil {
		res.any = vt.Keep.asAny()
	}
	return
}

// Can have the runtime types [*BetaToolUsesKeepParam], [*string]
type betaContextManagementConfigEditUnionParamKeep struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaToolUsesKeepParam:
//	case *string:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaContextManagementConfigEditUnionParamKeep) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaContextManagementConfigEditUnionParamKeep) GetType() *string {
	switch vt := u.any.(type) {
	case *BetaToolUsesKeepParam:
		return paramutil.AddrOrDefault(vt.Type)
	case *BetaClearThinking20251015EditKeepUnionParam:
		return vt.GetType()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaContextManagementConfigEditUnionParamKeep) GetValue() *int64 {
	switch vt := u.any.(type) {
	case *BetaToolUsesKeepParam:
		return (*int64)(&vt.Value)
	case *BetaClearThinking20251015EditKeepUnionParam:
		return vt.GetValue()
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaContextManagementResponse) RawJSON() string { return r.JSON.raw }
func (r *BetaContextManagementResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaContextManagementResponseAppliedEdit is implemented by each variant of
// [BetaContextManagementResponseAppliedEditUnion] to add type safety for the
// return type of [BetaContextManagementResponseAppliedEditUnion.AsAny]
type anyBetaContextManagementResponseAppliedEdit interface {
	implBetaContextManagementResponseAppliedEditUnion()
}

func (BetaClearToolUses20250919EditResponse) implBetaContextManagementResponseAppliedEditUnion() {}
func (BetaClearThinking20251015EditResponse) implBetaContextManagementResponseAppliedEditUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaContextManagementResponseAppliedEditUnion.AsAny().(type) {
//	case anthropic.BetaClearToolUses20250919EditResponse:
//	case anthropic.BetaClearThinking20251015EditResponse:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaContextManagementResponseAppliedEditUnion) AsAny() anyBetaContextManagementResponseAppliedEdit {
	switch u.Type {
	case "clear_tool_uses_20250919":
		return u.AsClearToolUses20250919()
	case "clear_thinking_20251015":
		return u.AsClearThinking20251015()
	}
	return nil
}

func (u BetaContextManagementResponseAppliedEditUnion) AsClearToolUses20250919() (v BetaClearToolUses20250919EditResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaContextManagementResponseAppliedEditUnion) AsClearThinking20251015() (v BetaClearThinking20251015EditResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaContextManagementResponseAppliedEditUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaContextManagementResponseAppliedEditUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaCountTokensContextManagementResponse) RawJSON() string { return r.JSON.raw }
func (r *BetaCountTokensContextManagementResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaDiagnostics) RawJSON() string { return r.JSON.raw }
func (r *BetaDiagnostics) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaDiagnosticsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaDiagnosticsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaDirectCaller) RawJSON() string { return r.JSON.raw }
func (r *BetaDirectCaller) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaDirectCaller to a BetaDirectCallerParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaDirectCallerParam.Overrides()
func (r BetaDirectCaller) ToParam() BetaDirectCallerParam {
	return param.Override[BetaDirectCallerParam](json.RawMessage(r.RawJSON()))
}

func (r BetaDirectCallerParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaDirectCallerParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaDocumentBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaDocumentBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaDocumentBlockSource is implemented by each variant of
// [BetaDocumentBlockSourceUnion] to add type safety for the return type of
// [BetaDocumentBlockSourceUnion.AsAny]
type anyBetaDocumentBlockSource interface {
	implBetaDocumentBlockSourceUnion()
}

func (BetaBase64PDFSource) implBetaDocumentBlockSourceUnion() {}
func (BetaPlainTextSource) implBetaDocumentBlockSourceUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaDocumentBlockSourceUnion.AsAny().(type) {
//	case anthropic.BetaBase64PDFSource:
//	case anthropic.BetaPlainTextSource:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaDocumentBlockSourceUnion) AsAny() anyBetaDocumentBlockSource {
	switch u.Type {
	case "base64":
		return u.AsBase64()
	case "text":
		return u.AsText()
	}
	return nil
}

func (u BetaDocumentBlockSourceUnion) AsBase64() (v BetaBase64PDFSource) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaDocumentBlockSourceUnion) AsText() (v BetaPlainTextSource) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaDocumentBlockSourceUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaDocumentBlockSourceUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaEncryptedCodeExecutionResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaEncryptedCodeExecutionResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaEncryptedCodeExecutionResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaEncryptedCodeExecutionResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaEndTurnStopDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaEndTurnStopDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaFallbackBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaFallbackBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaFallbackBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaFallbackBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaFallbackCreditNotApplied) RawJSON() string { return r.JSON.raw }
func (r *BetaFallbackCreditNotApplied) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaFallbackCreditRedeemed) RawJSON() string { return r.JSON.raw }
func (r *BetaFallbackCreditRedeemed) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaFallbackCreditTokenParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaFallbackCreditTokenParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaFallbackCreditUsage) RawJSON() string { return r.JSON.raw }
func (r *BetaFallbackCreditUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaFallbackCreditUsageStatus is implemented by each variant of
// [BetaFallbackCreditUsageStatusUnion] to add type safety for the return type of
// [BetaFallbackCreditUsageStatusUnion.AsAny]
type anyBetaFallbackCreditUsageStatus interface {
	implBetaFallbackCreditUsageStatusUnion()
}

func (BetaFallbackCreditRedeemed) implBetaFallbackCreditUsageStatusUnion()   {}
func (BetaFallbackCreditNotApplied) implBetaFallbackCreditUsageStatusUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaFallbackCreditUsageStatusUnion.AsAny().(type) {
//	case anthropic.BetaFallbackCreditRedeemed:
//	case anthropic.BetaFallbackCreditNotApplied:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaFallbackCreditUsageStatusUnion) AsAny() anyBetaFallbackCreditUsageStatus {
	switch u.Type {
	case "redeemed":
		return u.AsRedeemed()
	case "not_applied":
		return u.AsNotApplied()
	}
	return nil
}

func (u BetaFallbackCreditUsageStatusUnion) AsRedeemed() (v BetaFallbackCreditRedeemed) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaFallbackCreditUsageStatusUnion) AsNotApplied() (v BetaFallbackCreditNotApplied) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaFallbackCreditUsageStatusUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaFallbackCreditUsageStatusUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaFallbackInfo) RawJSON() string { return r.JSON.raw }
func (r *BetaFallbackInfo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaFallbackInfoParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaFallbackInfoParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaFallbackMessageIterationUsage) RawJSON() string { return r.JSON.raw }
func (r *BetaFallbackMessageIterationUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaFallbackParam) MarshalJSON() (data []byte, err error) {
	type shadow BetaFallbackParam
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *BetaFallbackParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaFallbackParamThinkingUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfEnabled, u.OfDisabled, u.OfBetweenTools, u.OfAdaptive)
}
func (u *BetaFallbackParamThinkingUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaFallbackParamThinkingUnion) asAny() any {
	if !param.IsOmitted(u.OfEnabled) {
		return u.OfEnabled
	} else if !param.IsOmitted(u.OfDisabled) {
		return u.OfDisabled
	} else if !param.IsOmitted(u.OfBetweenTools) {
		return u.OfBetweenTools
	} else if !param.IsOmitted(u.OfAdaptive) {
		return u.OfAdaptive
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaFallbackParamThinkingUnion) GetBudgetTokens() *int64 {
	if vt := u.OfEnabled; vt != nil {
		return &vt.BudgetTokens
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaFallbackParamThinkingUnion) GetType() *string {
	if vt := u.OfEnabled; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfDisabled; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfBetweenTools; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfAdaptive; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaFallbackParamThinkingUnion) GetDisplay() *string {
	if vt := u.OfEnabled; vt != nil {
		return (*string)(&vt.Display)
	} else if vt := u.OfAdaptive; vt != nil {
		return (*string)(&vt.Display)
	}
	return nil
}

// Returns a pointer to the underlying variant's BlockBinding property, if present.
func (u BetaFallbackParamThinkingUnion) GetBlockBinding() *BetaThinkingBlockBindingParam {
	if vt := u.OfEnabled; vt != nil {
		return &vt.BlockBinding
	} else if vt := u.OfAdaptive; vt != nil {
		return &vt.BlockBinding
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaFallbackRefusalTrigger) RawJSON() string { return r.JSON.raw }
func (r *BetaFallbackRefusalTrigger) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaFallbacksParamUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfBetaFallbackArray, u.OfDefault)
}
func (u *BetaFallbacksParamUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaFallbacksParamUnion) asAny() any {
	if !param.IsOmitted(u.OfBetaFallbackArray) {
		return &u.OfBetaFallbackArray
	} else if !param.IsOmitted(u.OfDefault) {
		return &u.OfDefault
	}
	return nil
}

func (r BetaFileDocumentSourceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaFileDocumentSourceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaFileImageSourceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaFileImageSourceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaImageBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaImageBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaImageBlockParamSourceUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfBase64, u.OfURL, u.OfFile)
}
func (u *BetaImageBlockParamSourceUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaImageBlockParamSourceUnion) asAny() any {
	if !param.IsOmitted(u.OfBase64) {
		return u.OfBase64
	} else if !param.IsOmitted(u.OfURL) {
		return u.OfURL
	} else if !param.IsOmitted(u.OfFile) {
		return u.OfFile
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaImageBlockParamSourceUnion) GetData() *string {
	if vt := u.OfBase64; vt != nil {
		return &vt.Data
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaImageBlockParamSourceUnion) GetMediaType() *string {
	if vt := u.OfBase64; vt != nil {
		return (*string)(&vt.MediaType)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaImageBlockParamSourceUnion) GetURL() *string {
	if vt := u.OfURL; vt != nil {
		return &vt.URL
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaImageBlockParamSourceUnion) GetFileID() *string {
	if vt := u.OfFile; vt != nil {
		return &vt.FileID
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaImageBlockParamSourceUnion) GetType() *string {
	if vt := u.OfBase64; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfURL; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfFile; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

func (r BetaImageTransformationsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaImageTransformationsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaIncompleteContentBlock is implemented by each variant of
// [BetaIncompleteContentBlockUnion] to add type safety for the return type of
// [BetaIncompleteContentBlockUnion.AsAny]
type anyBetaIncompleteContentBlock interface {
	implBetaIncompleteContentBlockUnion()
}

func (BetaIncompleteTextBlock) implBetaIncompleteContentBlockUnion()          {}
func (BetaIncompleteThinkingBlock) implBetaIncompleteContentBlockUnion()      {}
func (BetaIncompleteToolUseBlock) implBetaIncompleteContentBlockUnion()       {}
func (BetaIncompleteServerToolUseBlock) implBetaIncompleteContentBlockUnion() {}
func (BetaIncompleteMCPToolUseBlock) implBetaIncompleteContentBlockUnion()    {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaIncompleteContentBlockUnion.AsAny().(type) {
//	case anthropic.BetaIncompleteTextBlock:
//	case anthropic.BetaIncompleteThinkingBlock:
//	case anthropic.BetaIncompleteToolUseBlock:
//	case anthropic.BetaIncompleteServerToolUseBlock:
//	case anthropic.BetaIncompleteMCPToolUseBlock:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaIncompleteContentBlockUnion) AsAny() anyBetaIncompleteContentBlock {
	switch u.Type {
	case "incomplete_text":
		return u.AsIncompleteText()
	case "incomplete_thinking":
		return u.AsIncompleteThinking()
	case "incomplete_tool_use":
		return u.AsIncompleteToolUse()
	case "incomplete_server_tool_use":
		return u.AsIncompleteServerToolUse()
	case "incomplete_mcp_tool_use":
		return u.AsIncompleteMCPToolUse()
	}
	return nil
}

func (u BetaIncompleteContentBlockUnion) AsIncompleteText() (v BetaIncompleteTextBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaIncompleteContentBlockUnion) AsIncompleteThinking() (v BetaIncompleteThinkingBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaIncompleteContentBlockUnion) AsIncompleteToolUse() (v BetaIncompleteToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaIncompleteContentBlockUnion) AsIncompleteServerToolUse() (v BetaIncompleteServerToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaIncompleteContentBlockUnion) AsIncompleteMCPToolUse() (v BetaIncompleteMCPToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaIncompleteContentBlockUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaIncompleteContentBlockUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaIncompleteMCPToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaIncompleteMCPToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaIncompleteServerToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaIncompleteServerToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaIncompleteTextBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaIncompleteTextBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaIncompleteThinkingBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaIncompleteThinkingBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaIncompleteToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaIncompleteToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaInputJSONDelta) RawJSON() string { return r.JSON.raw }
func (r *BetaInputJSONDelta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaInputTokensClearAtLeastParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaInputTokensClearAtLeastParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaInputTokensTriggerParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaInputTokensTriggerParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaInputTransformation is implemented by each variant of
// [BetaInputTransformationUnion] to add type safety for the return type of
// [BetaInputTransformationUnion.AsAny]
type anyBetaInputTransformation interface {
	implBetaInputTransformationUnion()
}

func (BetaThinkingDroppedInputTransformation) implBetaInputTransformationUnion()         {}
func (BetaThinkingMismatchAllowedInputTransformation) implBetaInputTransformationUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaInputTransformationUnion.AsAny().(type) {
//	case anthropic.BetaThinkingDroppedInputTransformation:
//	case anthropic.BetaThinkingMismatchAllowedInputTransformation:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaInputTransformationUnion) AsAny() anyBetaInputTransformation {
	switch u.Type {
	case "thinking_dropped":
		return u.AsThinkingDropped()
	case "thinking_mismatch_allowed":
		return u.AsThinkingMismatchAllowed()
	}
	return nil
}

func (u BetaInputTransformationUnion) AsThinkingDropped() (v BetaThinkingDroppedInputTransformation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaInputTransformationUnion) AsThinkingMismatchAllowed() (v BetaThinkingMismatchAllowedInputTransformation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaInputTransformationUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaInputTransformationUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaIterationsUsageItem is implemented by each variant of
// [BetaIterationsUsageItemUnion] to add type safety for the return type of
// [BetaIterationsUsageItemUnion.AsAny]
type anyBetaIterationsUsageItem interface {
	implBetaIterationsUsageItemUnion()
}

func (BetaMessageIterationUsage) implBetaIterationsUsageItemUnion()         {}
func (BetaCompactionIterationUsage) implBetaIterationsUsageItemUnion()      {}
func (BetaAdvisorMessageIterationUsage) implBetaIterationsUsageItemUnion()  {}
func (BetaFallbackMessageIterationUsage) implBetaIterationsUsageItemUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaIterationsUsageItemUnion.AsAny().(type) {
//	case anthropic.BetaMessageIterationUsage:
//	case anthropic.BetaCompactionIterationUsage:
//	case anthropic.BetaAdvisorMessageIterationUsage:
//	case anthropic.BetaFallbackMessageIterationUsage:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaIterationsUsageItemUnion) AsAny() anyBetaIterationsUsageItem {
	switch u.Type {
	case "message":
		return u.AsMessage()
	case "compaction":
		return u.AsCompaction()
	case "advisor_message":
		return u.AsAdvisorMessage()
	case "fallback_message":
		return u.AsFallbackMessage()
	}
	return nil
}

func (u BetaIterationsUsageItemUnion) AsMessage() (v BetaMessageIterationUsage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaIterationsUsageItemUnion) AsCompaction() (v BetaCompactionIterationUsage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaIterationsUsageItemUnion) AsAdvisorMessage() (v BetaAdvisorMessageIterationUsage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaIterationsUsageItemUnion) AsFallbackMessage() (v BetaFallbackMessageIterationUsage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaIterationsUsageItemUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaIterationsUsageItemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaJSONOutputFormatParam) MarshalJSON() (data []byte, err error) {
	// Convert struct pointers and maps to json.RawMessage so the wire
	// payload contains a JSON schema, not the struct's field values.
	// Value receiver keeps the caller's Schema intact for auto-parse.
	if r.Schema != nil {
		raw, e := schemaToRaw(r.Schema)
		if e != nil {
			return nil, e
		}
		if raw != nil {
			r.Schema = raw
		}
	}
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaJSONOutputFormatParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMaxTokensStopDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaMaxTokensStopDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMCPTool) RawJSON() string { return r.JSON.raw }
func (r *BetaMCPTool) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMCPToolConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaMCPToolConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaMCPToolConfig to a BetaMCPToolConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaMCPToolConfigParam.Overrides()
func (r BetaMCPToolConfig) ToParam() BetaMCPToolConfigParam {
	return param.Override[BetaMCPToolConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaMCPToolConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaMCPToolConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMCPToolDefaultConfig) RawJSON() string { return r.JSON.raw }
func (r *BetaMCPToolDefaultConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaMCPToolDefaultConfig to a
// BetaMCPToolDefaultConfigParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaMCPToolDefaultConfigParam.Overrides()
func (r BetaMCPToolDefaultConfig) ToParam() BetaMCPToolDefaultConfigParam {
	return param.Override[BetaMCPToolDefaultConfigParam](json.RawMessage(r.RawJSON()))
}

func (r BetaMCPToolDefaultConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaMCPToolDefaultConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMCPToolListingBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaMCPToolListingBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaMCPToolListingBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaMCPToolListingBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMCPToolParamResp) RawJSON() string { return r.JSON.raw }
func (r *BetaMCPToolParamResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaMCPToolParamResp to a BetaMCPToolParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaMCPToolParam.Overrides()
func (r BetaMCPToolParamResp) ToParam() BetaMCPToolParam {
	return param.Override[BetaMCPToolParam](json.RawMessage(r.RawJSON()))
}

func (r BetaMCPToolParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaMCPToolParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMCPToolResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaMCPToolResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaMCPToolResultBlockContentUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaMCPToolResultBlockContentUnion) AsBetaMCPToolResultBlockContent() (v []BetaMCPToolResultContentUnion) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaMCPToolResultBlockContentUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaMCPToolResultBlockContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaMCPToolResultContent is implemented by each variant of
// [BetaMCPToolResultContentUnion] to add type safety for the return type of
// [BetaMCPToolResultContentUnion.AsAny]
type anyBetaMCPToolResultContent interface {
	implBetaMCPToolResultContentUnion()
}

func (BetaTextBlock) implBetaMCPToolResultContentUnion()               {}
func (BetaMCPToolResultImageBlock) implBetaMCPToolResultContentUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaMCPToolResultContentUnion.AsAny().(type) {
//	case anthropic.BetaTextBlock:
//	case anthropic.BetaMCPToolResultImageBlock:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaMCPToolResultContentUnion) AsAny() anyBetaMCPToolResultContent {
	switch u.Type {
	case "text":
		return u.AsText()
	case "image":
		return u.AsImage()
	}
	return nil
}

func (u BetaMCPToolResultContentUnion) AsText() (v BetaTextBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaMCPToolResultContentUnion) AsImage() (v BetaMCPToolResultImageBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaMCPToolResultContentUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaMCPToolResultContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaMCPToolResultContentParamUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfText, u.OfImage)
}
func (u *BetaMCPToolResultContentParamUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaMCPToolResultContentParamUnion) asAny() any {
	if !param.IsOmitted(u.OfText) {
		return u.OfText
	} else if !param.IsOmitted(u.OfImage) {
		return u.OfImage
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMCPToolResultContentParamUnion) GetText() *string {
	if vt := u.OfText; vt != nil {
		return &vt.Text
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMCPToolResultContentParamUnion) GetCacheControl() *BetaCacheControlEphemeralParam {
	if vt := u.OfText; vt != nil {
		return &vt.CacheControl
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMCPToolResultContentParamUnion) GetCitations() []BetaTextCitationParamUnion {
	if vt := u.OfText; vt != nil {
		return vt.Citations
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMCPToolResultContentParamUnion) GetSource() *BetaMCPToolResultImageBlockParamSourceUnion {
	if vt := u.OfImage; vt != nil {
		return &vt.Source
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMCPToolResultContentParamUnion) GetTransformations() *BetaImageTransformationsParam {
	if vt := u.OfImage; vt != nil {
		return &vt.Transformations
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMCPToolResultContentParamUnion) GetType() *string {
	if vt := u.OfText; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfImage; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaMCPToolResultImageBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaMCPToolResultImageBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaMCPToolResultImageBlockSource is implemented by each variant of
// [BetaMCPToolResultImageBlockSourceUnion] to add type safety for the return type
// of [BetaMCPToolResultImageBlockSourceUnion.AsAny]
type anyBetaMCPToolResultImageBlockSource interface {
	implBetaMCPToolResultImageBlockSourceUnion()
}

func (BetaBase64ImageSource) implBetaMCPToolResultImageBlockSourceUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaMCPToolResultImageBlockSourceUnion.AsAny().(type) {
//	case anthropic.BetaBase64ImageSource:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaMCPToolResultImageBlockSourceUnion) AsAny() anyBetaMCPToolResultImageBlockSource {
	switch u.Type {
	case "base64":
		return u.AsBase64()
	}
	return nil
}

func (u BetaMCPToolResultImageBlockSourceUnion) AsBase64() (v BetaBase64ImageSource) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaMCPToolResultImageBlockSourceUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaMCPToolResultImageBlockSourceUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaMCPToolResultImageBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaMCPToolResultImageBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaMCPToolResultImageBlockParamSourceUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfBase64)
}
func (u *BetaMCPToolResultImageBlockParamSourceUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaMCPToolResultImageBlockParamSourceUnion) asAny() any {
	if !param.IsOmitted(u.OfBase64) {
		return u.OfBase64
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMCPToolResultImageBlockParamSourceUnion) GetData() *string {
	if vt := u.OfBase64; vt != nil {
		return &vt.Data
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMCPToolResultImageBlockParamSourceUnion) GetMediaType() *string {
	if vt := u.OfBase64; vt != nil {
		return (*string)(&vt.MediaType)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMCPToolResultImageBlockParamSourceUnion) GetType() *string {
	if vt := u.OfBase64; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaMCPToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaMCPToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaMCPToolUseBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaMCPToolUseBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMCPToolset) RawJSON() string { return r.JSON.raw }
func (r *BetaMCPToolset) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaMCPToolset to a BetaMCPToolsetParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaMCPToolsetParam.Overrides()
func (r BetaMCPToolset) ToParam() BetaMCPToolsetParam {
	return param.Override[BetaMCPToolsetParam](json.RawMessage(r.RawJSON()))
}

func (r BetaMCPToolsetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaMCPToolsetParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMemoryTool20250818) RawJSON() string { return r.JSON.raw }
func (r *BetaMemoryTool20250818) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaMemoryTool20250818 to a BetaMemoryTool20250818Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaMemoryTool20250818Param.Overrides()
func (r BetaMemoryTool20250818) ToParam() BetaMemoryTool20250818Param {
	return param.Override[BetaMemoryTool20250818Param](json.RawMessage(r.RawJSON()))
}

func (r BetaMemoryTool20250818Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaMemoryTool20250818Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaMemoryTool20250818Command is implemented by each variant of
// [BetaMemoryTool20250818CommandUnion] to add type safety for the return type of
// [BetaMemoryTool20250818CommandUnion.AsAny]
type anyBetaMemoryTool20250818Command interface {
	implBetaMemoryTool20250818CommandUnion()
}

func (BetaMemoryTool20250818ViewCommand) implBetaMemoryTool20250818CommandUnion()       {}
func (BetaMemoryTool20250818CreateCommand) implBetaMemoryTool20250818CommandUnion()     {}
func (BetaMemoryTool20250818StrReplaceCommand) implBetaMemoryTool20250818CommandUnion() {}
func (BetaMemoryTool20250818InsertCommand) implBetaMemoryTool20250818CommandUnion()     {}
func (BetaMemoryTool20250818DeleteCommand) implBetaMemoryTool20250818CommandUnion()     {}
func (BetaMemoryTool20250818RenameCommand) implBetaMemoryTool20250818CommandUnion()     {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaMemoryTool20250818CommandUnion.AsAny().(type) {
//	case anthropic.BetaMemoryTool20250818ViewCommand:
//	case anthropic.BetaMemoryTool20250818CreateCommand:
//	case anthropic.BetaMemoryTool20250818StrReplaceCommand:
//	case anthropic.BetaMemoryTool20250818InsertCommand:
//	case anthropic.BetaMemoryTool20250818DeleteCommand:
//	case anthropic.BetaMemoryTool20250818RenameCommand:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaMemoryTool20250818CommandUnion) AsAny() anyBetaMemoryTool20250818Command {
	switch u.Command {
	case "view":
		return u.AsView()
	case "create":
		return u.AsCreate()
	case "str_replace":
		return u.AsStrReplace()
	case "insert":
		return u.AsInsert()
	case "delete":
		return u.AsDelete()
	case "rename":
		return u.AsRename()
	}
	return nil
}

func (u BetaMemoryTool20250818CommandUnion) AsView() (v BetaMemoryTool20250818ViewCommand) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaMemoryTool20250818CommandUnion) AsCreate() (v BetaMemoryTool20250818CreateCommand) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaMemoryTool20250818CommandUnion) AsStrReplace() (v BetaMemoryTool20250818StrReplaceCommand) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaMemoryTool20250818CommandUnion) AsInsert() (v BetaMemoryTool20250818InsertCommand) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaMemoryTool20250818CommandUnion) AsDelete() (v BetaMemoryTool20250818DeleteCommand) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaMemoryTool20250818CommandUnion) AsRename() (v BetaMemoryTool20250818RenameCommand) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaMemoryTool20250818CommandUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaMemoryTool20250818CommandUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMemoryTool20250818CreateCommand) RawJSON() string { return r.JSON.raw }
func (r *BetaMemoryTool20250818CreateCommand) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMemoryTool20250818DeleteCommand) RawJSON() string { return r.JSON.raw }
func (r *BetaMemoryTool20250818DeleteCommand) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMemoryTool20250818InsertCommand) RawJSON() string { return r.JSON.raw }
func (r *BetaMemoryTool20250818InsertCommand) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMemoryTool20250818RenameCommand) RawJSON() string { return r.JSON.raw }
func (r *BetaMemoryTool20250818RenameCommand) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMemoryTool20250818StrReplaceCommand) RawJSON() string { return r.JSON.raw }
func (r *BetaMemoryTool20250818StrReplaceCommand) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMemoryTool20250818ViewCommand) RawJSON() string { return r.JSON.raw }
func (r *BetaMemoryTool20250818ViewCommand) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMessage) RawJSON() string { return r.JSON.raw }
func (r *BetaMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMessageDeltaUsage) RawJSON() string { return r.JSON.raw }
func (r *BetaMessageDeltaUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaMessageIterationUsage) RawJSON() string { return r.JSON.raw }
func (r *BetaMessageIterationUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaMessageParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfUser, u.OfAssistant, u.OfSystem)
}
func (u *BetaMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaMessageParam) asAny() any {
	if !param.IsOmitted(u.OfUser) {
		return u.OfUser
	} else if !param.IsOmitted(u.OfAssistant) {
		return u.OfAssistant
	} else if !param.IsOmitted(u.OfSystem) {
		return u.OfSystem
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageParam) GetClearAt() *string {
	if vt := u.OfSystem; vt != nil {
		return (*string)(&vt.ClearAt)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageParam) GetOutputConfig() *BetaSystemMessageOutputConfigParam {
	if vt := u.OfSystem; vt != nil {
		return &vt.OutputConfig
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageParam) GetRole() *string {
	if vt := u.OfUser; vt != nil {
		return paramutil.AddrOrDefault(vt.Role)
	} else if vt := u.OfAssistant; vt != nil {
		return paramutil.AddrOrDefault(vt.Role)
	} else if vt := u.OfSystem; vt != nil {
		return paramutil.AddrOrDefault(vt.Role)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaMessageParam) GetContent() (res betaMessageParamContent) {
	if vt := u.OfUser; vt != nil {
		res.any = &vt.Content
	} else if vt := u.OfAssistant; vt != nil {
		res.any = &vt.Content
	} else if vt := u.OfSystem; vt != nil {
		res.any = &vt.Content
	}
	return
}

// Can have the runtime types [*[]BetaContentBlockParamUnion],
// [*[]BetaSystemMessageParamContentUnion]
type betaMessageParamContent struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *[]anthropic.BetaContentBlockParamUnion:
//	case *[]anthropic.BetaSystemMessageParamContentUnion:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageParamContent) AsAny() any { return u.any }

func (u BetaMessageThreadParamUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfCreate, u.OfContinue)
}
func (u *BetaMessageThreadParamUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaMessageThreadParamUnion) asAny() any {
	if !param.IsOmitted(u.OfCreate) {
		return u.OfCreate
	} else if !param.IsOmitted(u.OfContinue) {
		return u.OfContinue
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageThreadParamUnion) GetPreviousMessageID() *string {
	if vt := u.OfContinue; vt != nil {
		return &vt.PreviousMessageID
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageThreadParamUnion) GetType() *string {
	if vt := u.OfCreate; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfContinue; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaMessageTokensCount) RawJSON() string { return r.JSON.raw }
func (r *BetaMessageTokensCount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaMetadataParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaMetadataParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaModelContextWindowExceededStopDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaModelContextWindowExceededStopDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaOutputConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaOutputConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaOutputTokensDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaOutputTokensDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaPauseStopDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaPauseStopDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaPlainTextSource) RawJSON() string { return r.JSON.raw }
func (r *BetaPlainTextSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaPlainTextSource to a BetaPlainTextSourceParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaPlainTextSourceParam.Overrides()
func (r BetaPlainTextSource) ToParam() BetaPlainTextSourceParam {
	return param.Override[BetaPlainTextSourceParam](json.RawMessage(r.RawJSON()))
}

func (r BetaPlainTextSourceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaPlainTextSourceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaRawContentBlockDelta is implemented by each variant of
// [BetaRawContentBlockDeltaUnion] to add type safety for the return type of
// [BetaRawContentBlockDeltaUnion.AsAny]
type anyBetaRawContentBlockDelta interface {
	implBetaRawContentBlockDeltaUnion()
}

func (BetaTextDelta) implBetaRawContentBlockDeltaUnion()                   {}
func (BetaInputJSONDelta) implBetaRawContentBlockDeltaUnion()              {}
func (BetaCitationsDelta) implBetaRawContentBlockDeltaUnion()              {}
func (BetaThinkingDelta) implBetaRawContentBlockDeltaUnion()               {}
func (BetaSignatureDelta) implBetaRawContentBlockDeltaUnion()              {}
func (BetaCompactionContentBlockDelta) implBetaRawContentBlockDeltaUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaRawContentBlockDeltaUnion.AsAny().(type) {
//	case anthropic.BetaTextDelta:
//	case anthropic.BetaInputJSONDelta:
//	case anthropic.BetaCitationsDelta:
//	case anthropic.BetaThinkingDelta:
//	case anthropic.BetaSignatureDelta:
//	case anthropic.BetaCompactionContentBlockDelta:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaRawContentBlockDeltaUnion) AsAny() anyBetaRawContentBlockDelta {
	switch u.Type {
	case "text_delta":
		return u.AsTextDelta()
	case "input_json_delta":
		return u.AsInputJSONDelta()
	case "citations_delta":
		return u.AsCitationsDelta()
	case "thinking_delta":
		return u.AsThinkingDelta()
	case "signature_delta":
		return u.AsSignatureDelta()
	case "compaction_delta":
		return u.AsCompactionDelta()
	}
	return nil
}

func (u BetaRawContentBlockDeltaUnion) AsTextDelta() (v BetaTextDelta) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockDeltaUnion) AsInputJSONDelta() (v BetaInputJSONDelta) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockDeltaUnion) AsCitationsDelta() (v BetaCitationsDelta) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockDeltaUnion) AsThinkingDelta() (v BetaThinkingDelta) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockDeltaUnion) AsSignatureDelta() (v BetaSignatureDelta) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockDeltaUnion) AsCompactionDelta() (v BetaCompactionContentBlockDelta) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaRawContentBlockDeltaUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaRawContentBlockDeltaUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaRawContentBlockDeltaEvent) RawJSON() string { return r.JSON.raw }
func (r *BetaRawContentBlockDeltaEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaRawContentBlockStartEvent) RawJSON() string { return r.JSON.raw }
func (r *BetaRawContentBlockStartEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaRawContentBlockStartEventContentBlock is implemented by each variant of
// [BetaRawContentBlockStartEventContentBlockUnion] to add type safety for the
// return type of [BetaRawContentBlockStartEventContentBlockUnion.AsAny]
type anyBetaRawContentBlockStartEventContentBlock interface {
	implBetaRawContentBlockStartEventContentBlockUnion()
}

func (BetaTextBlock) implBetaRawContentBlockStartEventContentBlockUnion()                        {}
func (BetaThinkingBlock) implBetaRawContentBlockStartEventContentBlockUnion()                    {}
func (BetaRedactedThinkingBlock) implBetaRawContentBlockStartEventContentBlockUnion()            {}
func (BetaToolUseBlock) implBetaRawContentBlockStartEventContentBlockUnion()                     {}
func (BetaServerToolUseBlock) implBetaRawContentBlockStartEventContentBlockUnion()               {}
func (BetaWebSearchToolResultBlock) implBetaRawContentBlockStartEventContentBlockUnion()         {}
func (BetaWebFetchToolResultBlock) implBetaRawContentBlockStartEventContentBlockUnion()          {}
func (BetaAdvisorToolResultBlock) implBetaRawContentBlockStartEventContentBlockUnion()           {}
func (BetaCodeExecutionToolResultBlock) implBetaRawContentBlockStartEventContentBlockUnion()     {}
func (BetaBashCodeExecutionToolResultBlock) implBetaRawContentBlockStartEventContentBlockUnion() {}
func (BetaTextEditorCodeExecutionToolResultBlock) implBetaRawContentBlockStartEventContentBlockUnion() {
}
func (BetaToolSearchToolResultBlock) implBetaRawContentBlockStartEventContentBlockUnion() {}
func (BetaMCPToolUseBlock) implBetaRawContentBlockStartEventContentBlockUnion()           {}
func (BetaMCPToolResultBlock) implBetaRawContentBlockStartEventContentBlockUnion()        {}
func (BetaContainerUploadBlock) implBetaRawContentBlockStartEventContentBlockUnion()      {}
func (BetaCompactionBlock) implBetaRawContentBlockStartEventContentBlockUnion()           {}
func (BetaFallbackBlock) implBetaRawContentBlockStartEventContentBlockUnion()             {}
func (BetaMCPToolListingBlock) implBetaRawContentBlockStartEventContentBlockUnion()       {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaRawContentBlockStartEventContentBlockUnion.AsAny().(type) {
//	case anthropic.BetaTextBlock:
//	case anthropic.BetaThinkingBlock:
//	case anthropic.BetaRedactedThinkingBlock:
//	case anthropic.BetaToolUseBlock:
//	case anthropic.BetaServerToolUseBlock:
//	case anthropic.BetaWebSearchToolResultBlock:
//	case anthropic.BetaWebFetchToolResultBlock:
//	case anthropic.BetaAdvisorToolResultBlock:
//	case anthropic.BetaCodeExecutionToolResultBlock:
//	case anthropic.BetaBashCodeExecutionToolResultBlock:
//	case anthropic.BetaTextEditorCodeExecutionToolResultBlock:
//	case anthropic.BetaToolSearchToolResultBlock:
//	case anthropic.BetaMCPToolUseBlock:
//	case anthropic.BetaMCPToolResultBlock:
//	case anthropic.BetaContainerUploadBlock:
//	case anthropic.BetaCompactionBlock:
//	case anthropic.BetaFallbackBlock:
//	case anthropic.BetaMCPToolListingBlock:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaRawContentBlockStartEventContentBlockUnion) AsAny() anyBetaRawContentBlockStartEventContentBlock {
	switch u.Type {
	case "text":
		return u.AsText()
	case "thinking":
		return u.AsThinking()
	case "redacted_thinking":
		return u.AsRedactedThinking()
	case "tool_use":
		return u.AsToolUse()
	case "server_tool_use":
		return u.AsServerToolUse()
	case "web_search_tool_result":
		return u.AsWebSearchToolResult()
	case "web_fetch_tool_result":
		return u.AsWebFetchToolResult()
	case "advisor_tool_result":
		return u.AsAdvisorToolResult()
	case "code_execution_tool_result":
		return u.AsCodeExecutionToolResult()
	case "bash_code_execution_tool_result":
		return u.AsBashCodeExecutionToolResult()
	case "text_editor_code_execution_tool_result":
		return u.AsTextEditorCodeExecutionToolResult()
	case "tool_search_tool_result":
		return u.AsToolSearchToolResult()
	case "mcp_tool_use":
		return u.AsMCPToolUse()
	case "mcp_tool_result":
		return u.AsMCPToolResult()
	case "container_upload":
		return u.AsContainerUpload()
	case "compaction":
		return u.AsCompaction()
	case "fallback":
		return u.AsFallback()
	case "mcp_tool_listing":
		return u.AsMCPToolListing()
	}
	return nil
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsText() (v BetaTextBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsThinking() (v BetaThinkingBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsRedactedThinking() (v BetaRedactedThinkingBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsToolUse() (v BetaToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsServerToolUse() (v BetaServerToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsWebSearchToolResult() (v BetaWebSearchToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsWebFetchToolResult() (v BetaWebFetchToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsAdvisorToolResult() (v BetaAdvisorToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsCodeExecutionToolResult() (v BetaCodeExecutionToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsBashCodeExecutionToolResult() (v BetaBashCodeExecutionToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsTextEditorCodeExecutionToolResult() (v BetaTextEditorCodeExecutionToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsToolSearchToolResult() (v BetaToolSearchToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsMCPToolUse() (v BetaMCPToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsMCPToolResult() (v BetaMCPToolResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsContainerUpload() (v BetaContainerUploadBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsCompaction() (v BetaCompactionBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsFallback() (v BetaFallbackBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawContentBlockStartEventContentBlockUnion) AsMCPToolListing() (v BetaMCPToolListingBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaRawContentBlockStartEventContentBlockUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaRawContentBlockStartEventContentBlockUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaRawContentBlockStartEventContentBlockUnionCaller) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaRawContentBlockStartEventContentBlockUnionContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaRawContentBlockStartEventContentBlockUnionContentContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaRawContentBlockStopEvent) RawJSON() string { return r.JSON.raw }
func (r *BetaRawContentBlockStopEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaRawMessageDeltaEvent) RawJSON() string { return r.JSON.raw }
func (r *BetaRawMessageDeltaEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaRawMessageDeltaEventDelta) RawJSON() string { return r.JSON.raw }
func (r *BetaRawMessageDeltaEventDelta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaRawMessageStartEvent) RawJSON() string { return r.JSON.raw }
func (r *BetaRawMessageStartEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaRawMessageStopEvent) RawJSON() string { return r.JSON.raw }
func (r *BetaRawMessageStopEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaRawMessageStreamEvent is implemented by each variant of
// [BetaRawMessageStreamEventUnion] to add type safety for the return type of
// [BetaRawMessageStreamEventUnion.AsAny]
type anyBetaRawMessageStreamEvent interface {
	implBetaRawMessageStreamEventUnion()
}

func (BetaRawMessageStartEvent) implBetaRawMessageStreamEventUnion()      {}
func (BetaRawMessageDeltaEvent) implBetaRawMessageStreamEventUnion()      {}
func (BetaRawMessageStopEvent) implBetaRawMessageStreamEventUnion()       {}
func (BetaRawContentBlockStartEvent) implBetaRawMessageStreamEventUnion() {}
func (BetaRawContentBlockDeltaEvent) implBetaRawMessageStreamEventUnion() {}
func (BetaRawContentBlockStopEvent) implBetaRawMessageStreamEventUnion()  {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaRawMessageStreamEventUnion.AsAny().(type) {
//	case anthropic.BetaRawMessageStartEvent:
//	case anthropic.BetaRawMessageDeltaEvent:
//	case anthropic.BetaRawMessageStopEvent:
//	case anthropic.BetaRawContentBlockStartEvent:
//	case anthropic.BetaRawContentBlockDeltaEvent:
//	case anthropic.BetaRawContentBlockStopEvent:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaRawMessageStreamEventUnion) AsAny() anyBetaRawMessageStreamEvent {
	switch u.Type {
	case "message_start":
		return u.AsMessageStart()
	case "message_delta":
		return u.AsMessageDelta()
	case "message_stop":
		return u.AsMessageStop()
	case "content_block_start":
		return u.AsContentBlockStart()
	case "content_block_delta":
		return u.AsContentBlockDelta()
	case "content_block_stop":
		return u.AsContentBlockStop()
	}
	return nil
}

func (u BetaRawMessageStreamEventUnion) AsMessageStart() (v BetaRawMessageStartEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawMessageStreamEventUnion) AsMessageDelta() (v BetaRawMessageDeltaEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawMessageStreamEventUnion) AsMessageStop() (v BetaRawMessageStopEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawMessageStreamEventUnion) AsContentBlockStart() (v BetaRawContentBlockStartEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawMessageStreamEventUnion) AsContentBlockDelta() (v BetaRawContentBlockDeltaEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRawMessageStreamEventUnion) AsContentBlockStop() (v BetaRawContentBlockStopEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaRawMessageStreamEventUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaRawMessageStreamEventUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaRawMessageStreamEventUnionDelta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaRedactedThinkingBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaRedactedThinkingBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaRedactedThinkingBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaRedactedThinkingBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaRefusalStopDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaRefusalStopDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaRefusalStopDetailsResumption is implemented by each variant of
// [BetaRefusalStopDetailsResumptionUnion] to add type safety for the return type
// of [BetaRefusalStopDetailsResumptionUnion.AsAny]
type anyBetaRefusalStopDetailsResumption interface {
	implBetaRefusalStopDetailsResumptionUnion()
}

func (BetaResumptionAvailableOnOtherModel) implBetaRefusalStopDetailsResumptionUnion() {}
func (BetaResumptionUnavailable) implBetaRefusalStopDetailsResumptionUnion()           {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaRefusalStopDetailsResumptionUnion.AsAny().(type) {
//	case anthropic.BetaResumptionAvailableOnOtherModel:
//	case anthropic.BetaResumptionUnavailable:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaRefusalStopDetailsResumptionUnion) AsAny() anyBetaRefusalStopDetailsResumption {
	switch u.Type {
	case "available_on_other_model":
		return u.AsAvailableOnOtherModel()
	case "unavailable":
		return u.AsUnavailable()
	}
	return nil
}

func (u BetaRefusalStopDetailsResumptionUnion) AsAvailableOnOtherModel() (v BetaResumptionAvailableOnOtherModel) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaRefusalStopDetailsResumptionUnion) AsUnavailable() (v BetaResumptionUnavailable) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaRefusalStopDetailsResumptionUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaRefusalStopDetailsResumptionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaRequestDocumentBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaRequestDocumentBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaRequestDocumentBlockSourceUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfBase64,
		u.OfText,
		u.OfContent,
		u.OfURL,
		u.OfFile)
}
func (u *BetaRequestDocumentBlockSourceUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaRequestDocumentBlockSourceUnionParam) asAny() any {
	if !param.IsOmitted(u.OfBase64) {
		return u.OfBase64
	} else if !param.IsOmitted(u.OfText) {
		return u.OfText
	} else if !param.IsOmitted(u.OfContent) {
		return u.OfContent
	} else if !param.IsOmitted(u.OfURL) {
		return u.OfURL
	} else if !param.IsOmitted(u.OfFile) {
		return u.OfFile
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestDocumentBlockSourceUnionParam) GetContent() *BetaContentBlockSourceContentUnionParam {
	if vt := u.OfContent; vt != nil {
		return &vt.Content
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestDocumentBlockSourceUnionParam) GetURL() *string {
	if vt := u.OfURL; vt != nil {
		return &vt.URL
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestDocumentBlockSourceUnionParam) GetFileID() *string {
	if vt := u.OfFile; vt != nil {
		return &vt.FileID
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestDocumentBlockSourceUnionParam) GetData() *string {
	if vt := u.OfBase64; vt != nil {
		return (*string)(&vt.Data)
	} else if vt := u.OfText; vt != nil {
		return (*string)(&vt.Data)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestDocumentBlockSourceUnionParam) GetMediaType() *string {
	if vt := u.OfBase64; vt != nil {
		return paramutil.AddrOrDefault(vt.MediaType)
	} else if vt := u.OfText; vt != nil {
		return paramutil.AddrOrDefault(vt.MediaType)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestDocumentBlockSourceUnionParam) GetType() *string {
	if vt := u.OfBase64; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfText; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfContent; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfURL; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfFile; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

func (r BetaRequestMCPServerToolConfigurationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaRequestMCPServerToolConfigurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaRequestMCPServerURLDefinitionParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaRequestMCPServerURLDefinitionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaRequestMCPToolResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaRequestMCPToolResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaRequestMCPToolResultBlockParamContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfString, u.OfBetaMCPToolResultBlockContent)
}
func (u *BetaRequestMCPToolResultBlockParamContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaRequestMCPToolResultBlockParamContentUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfBetaMCPToolResultBlockContent) {
		return &u.OfBetaMCPToolResultBlockContent
	}
	return nil
}

func (r BetaRequestToolAdditionBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaRequestToolAdditionBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaRequestToolAdditionBlockToolUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfToolReference, u.OfMCPToolReference, u.OfMCPToolsetReference, u.OfToolDefinition)
}
func (u *BetaRequestToolAdditionBlockToolUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaRequestToolAdditionBlockToolUnionParam) asAny() any {
	if !param.IsOmitted(u.OfToolReference) {
		return u.OfToolReference
	} else if !param.IsOmitted(u.OfMCPToolReference) {
		return u.OfMCPToolReference
	} else if !param.IsOmitted(u.OfMCPToolsetReference) {
		return u.OfMCPToolsetReference
	} else if !param.IsOmitted(u.OfToolDefinition) {
		return u.OfToolDefinition
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestToolAdditionBlockToolUnionParam) GetDefinition() *BetaToolUnionParam {
	if vt := u.OfToolDefinition; vt != nil {
		return &vt.Definition
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestToolAdditionBlockToolUnionParam) GetName() *string {
	if vt := u.OfToolReference; vt != nil {
		return (*string)(&vt.Name)
	} else if vt := u.OfMCPToolReference; vt != nil {
		return (*string)(&vt.Name)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestToolAdditionBlockToolUnionParam) GetType() *string {
	if vt := u.OfToolReference; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfMCPToolReference; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfMCPToolsetReference; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolDefinition; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestToolAdditionBlockToolUnionParam) GetServerName() *string {
	if vt := u.OfMCPToolReference; vt != nil {
		return (*string)(&vt.ServerName)
	} else if vt := u.OfMCPToolsetReference; vt != nil {
		return (*string)(&vt.ServerName)
	}
	return nil
}

func (r BetaRequestToolRemovalBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaRequestToolRemovalBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaRequestToolRemovalBlockToolUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfToolReference, u.OfMCPToolReference, u.OfMCPToolsetReference)
}
func (u *BetaRequestToolRemovalBlockToolUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaRequestToolRemovalBlockToolUnionParam) asAny() any {
	if !param.IsOmitted(u.OfToolReference) {
		return u.OfToolReference
	} else if !param.IsOmitted(u.OfMCPToolReference) {
		return u.OfMCPToolReference
	} else if !param.IsOmitted(u.OfMCPToolsetReference) {
		return u.OfMCPToolsetReference
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestToolRemovalBlockToolUnionParam) GetName() *string {
	if vt := u.OfToolReference; vt != nil {
		return (*string)(&vt.Name)
	} else if vt := u.OfMCPToolReference; vt != nil {
		return (*string)(&vt.Name)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestToolRemovalBlockToolUnionParam) GetType() *string {
	if vt := u.OfToolReference; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfMCPToolReference; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfMCPToolsetReference; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaRequestToolRemovalBlockToolUnionParam) GetServerName() *string {
	if vt := u.OfMCPToolReference; vt != nil {
		return (*string)(&vt.ServerName)
	} else if vt := u.OfMCPToolsetReference; vt != nil {
		return (*string)(&vt.ServerName)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaResponseTool) RawJSON() string { return r.JSON.raw }
func (r *BetaResponseTool) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaResponseToolAdditionBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaResponseToolAdditionBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaResponseToolAdditionBlockTool is implemented by each variant of
// [BetaResponseToolAdditionBlockToolUnion] to add type safety for the return type
// of [BetaResponseToolAdditionBlockToolUnion.AsAny]
type anyBetaResponseToolAdditionBlockTool interface {
	implBetaResponseToolAdditionBlockToolUnion()
}

func (BetaResponseToolChangeToolReference) implBetaResponseToolAdditionBlockToolUnion()       {}
func (BetaResponseToolChangeMCPToolReference) implBetaResponseToolAdditionBlockToolUnion()    {}
func (BetaResponseToolChangeMCPToolsetReference) implBetaResponseToolAdditionBlockToolUnion() {}
func (BetaToolChangeToolDefinition) implBetaResponseToolAdditionBlockToolUnion()              {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaResponseToolAdditionBlockToolUnion.AsAny().(type) {
//	case anthropic.BetaResponseToolChangeToolReference:
//	case anthropic.BetaResponseToolChangeMCPToolReference:
//	case anthropic.BetaResponseToolChangeMCPToolsetReference:
//	case anthropic.BetaToolChangeToolDefinition:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaResponseToolAdditionBlockToolUnion) AsAny() anyBetaResponseToolAdditionBlockTool {
	switch u.Type {
	case "tool_reference":
		return u.AsToolReference()
	case "mcp_tool_reference":
		return u.AsMCPToolReference()
	case "mcp_toolset_reference":
		return u.AsMCPToolsetReference()
	case "tool_definition":
		return u.AsToolDefinition()
	}
	return nil
}

func (u BetaResponseToolAdditionBlockToolUnion) AsToolReference() (v BetaResponseToolChangeToolReference) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolAdditionBlockToolUnion) AsMCPToolReference() (v BetaResponseToolChangeMCPToolReference) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolAdditionBlockToolUnion) AsMCPToolsetReference() (v BetaResponseToolChangeMCPToolsetReference) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolAdditionBlockToolUnion) AsToolDefinition() (v BetaToolChangeToolDefinition) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaResponseToolAdditionBlockToolUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaResponseToolAdditionBlockToolUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaResponseToolChangeMCPToolReference) RawJSON() string { return r.JSON.raw }
func (r *BetaResponseToolChangeMCPToolReference) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaResponseToolChangeMCPToolsetReference) RawJSON() string { return r.JSON.raw }
func (r *BetaResponseToolChangeMCPToolsetReference) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaResponseToolChangeToolReference) RawJSON() string { return r.JSON.raw }
func (r *BetaResponseToolChangeToolReference) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaResponseToolInputSchema) RawJSON() string { return r.JSON.raw }
func (r *BetaResponseToolInputSchema) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaResponseToolRemovalBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaResponseToolRemovalBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaResponseToolRemovalBlockTool is implemented by each variant of
// [BetaResponseToolRemovalBlockToolUnion] to add type safety for the return type
// of [BetaResponseToolRemovalBlockToolUnion.AsAny]
type anyBetaResponseToolRemovalBlockTool interface {
	implBetaResponseToolRemovalBlockToolUnion()
}

func (BetaResponseToolChangeToolReference) implBetaResponseToolRemovalBlockToolUnion()       {}
func (BetaResponseToolChangeMCPToolReference) implBetaResponseToolRemovalBlockToolUnion()    {}
func (BetaResponseToolChangeMCPToolsetReference) implBetaResponseToolRemovalBlockToolUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaResponseToolRemovalBlockToolUnion.AsAny().(type) {
//	case anthropic.BetaResponseToolChangeToolReference:
//	case anthropic.BetaResponseToolChangeMCPToolReference:
//	case anthropic.BetaResponseToolChangeMCPToolsetReference:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaResponseToolRemovalBlockToolUnion) AsAny() anyBetaResponseToolRemovalBlockTool {
	switch u.Type {
	case "tool_reference":
		return u.AsToolReference()
	case "mcp_tool_reference":
		return u.AsMCPToolReference()
	case "mcp_toolset_reference":
		return u.AsMCPToolsetReference()
	}
	return nil
}

func (u BetaResponseToolRemovalBlockToolUnion) AsToolReference() (v BetaResponseToolChangeToolReference) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolRemovalBlockToolUnion) AsMCPToolReference() (v BetaResponseToolChangeMCPToolReference) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolRemovalBlockToolUnion) AsMCPToolsetReference() (v BetaResponseToolChangeMCPToolsetReference) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaResponseToolRemovalBlockToolUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaResponseToolRemovalBlockToolUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaResponseToolUnion) AsResponseTool() (v BetaResponseTool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsBashTool20241022() (v BetaToolBash20241022) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsBashTool20250124() (v BetaToolBash20250124) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsCodeExecutionTool20250522() (v BetaCodeExecutionTool20250522) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsCodeExecutionTool20250825() (v BetaCodeExecutionTool20250825) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsCodeExecutionTool20260120() (v BetaCodeExecutionTool20260120) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsCodeExecutionTool20260521() (v BetaCodeExecutionTool20260521) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsBrowserToolset20260801() (v BetaBrowserToolset20260801) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsComputerUseTool20241022() (v BetaToolComputerUse20241022) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsMemoryTool20250818() (v BetaMemoryTool20250818) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsComputerUseTool20250124() (v BetaToolComputerUse20250124) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsTextEditor20241022() (v BetaToolTextEditor20241022) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsComputerUseTool20251124() (v BetaToolComputerUse20251124) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsComputerToolset20260801() (v BetaComputerToolset20260801) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsTextEditor20250124() (v BetaToolTextEditor20250124) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsTextEditor20250429() (v BetaToolTextEditor20250429) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsTextEditor20250728() (v BetaToolTextEditor20250728) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsWebSearchTool20250305() (v BetaWebSearchTool20250305) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsWebFetchTool20250910() (v BetaWebFetchTool20250910) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsWebSearchTool20260209() (v BetaWebSearchTool20260209) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsWebFetchTool20260209() (v BetaWebFetchTool20260209) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsWebFetchTool20260309() (v BetaWebFetchTool20260309) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsWebSearchTool20260318() (v BetaWebSearchTool20260318) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsWebFetchTool20260318() (v BetaWebFetchTool20260318) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsAdvisorTool20260301() (v BetaAdvisorTool20260301) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsToolSearchToolBm25_20251119() (v BetaToolSearchToolBm25_20251119) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsToolSearchToolRegex20251119() (v BetaToolSearchToolRegex20251119) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsMCPToolset() (v BetaMCPToolset) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaResponseToolUnion) AsWaitTool20261101() (v BetaWaitTool20261101) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaResponseToolUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaResponseToolUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigs) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsDoubleClick) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsHoldKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsLeftClick) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsLeftClickDrag) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsLeftMouseDown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsLeftMouseUp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsMiddleClick) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsMouseMove) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsRightClick) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsScreenshot) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsScroll) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsTripleClick) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsType) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsWait) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaResponseToolUnionConfigsZoom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaResumptionAvailable) RawJSON() string { return r.JSON.raw }
func (r *BetaResumptionAvailable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaResumptionAvailableOnOtherModel) RawJSON() string { return r.JSON.raw }
func (r *BetaResumptionAvailableOnOtherModel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaResumptionDisabledParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaResumptionDisabledParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaResumptionEnabledParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaResumptionEnabledParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaResumptionParamUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfEnabled, u.OfDisabled)
}
func (u *BetaResumptionParamUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaResumptionParamUnion) asAny() any {
	if !param.IsOmitted(u.OfEnabled) {
		return u.OfEnabled
	} else if !param.IsOmitted(u.OfDisabled) {
		return u.OfDisabled
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaResumptionParamUnion) GetToken() *string {
	if vt := u.OfEnabled; vt != nil && vt.Token.Valid() {
		return &vt.Token.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaResumptionParamUnion) GetType() *string {
	if vt := u.OfEnabled; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfDisabled; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaResumptionUnavailable) RawJSON() string { return r.JSON.raw }
func (r *BetaResumptionUnavailable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaSchemaEnforcementFailedStopDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaSchemaEnforcementFailedStopDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaSearchResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaSearchResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaServerTimeoutStopDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaServerTimeoutStopDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaServerToolCaller) RawJSON() string { return r.JSON.raw }
func (r *BetaServerToolCaller) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaServerToolCaller to a BetaServerToolCallerParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaServerToolCallerParam.Overrides()
func (r BetaServerToolCaller) ToParam() BetaServerToolCallerParam {
	return param.Override[BetaServerToolCallerParam](json.RawMessage(r.RawJSON()))
}

func (r BetaServerToolCallerParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaServerToolCallerParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaServerToolCaller20260120) RawJSON() string { return r.JSON.raw }
func (r *BetaServerToolCaller20260120) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaServerToolCaller20260120 to a
// BetaServerToolCaller20260120Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaServerToolCaller20260120Param.Overrides()
func (r BetaServerToolCaller20260120) ToParam() BetaServerToolCaller20260120Param {
	return param.Override[BetaServerToolCaller20260120Param](json.RawMessage(r.RawJSON()))
}

func (r BetaServerToolCaller20260120Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaServerToolCaller20260120Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaServerToolUsage) RawJSON() string { return r.JSON.raw }
func (r *BetaServerToolUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaServerToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaServerToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaServerToolUseBlockCaller is implemented by each variant of
// [BetaServerToolUseBlockCallerUnion] to add type safety for the return type of
// [BetaServerToolUseBlockCallerUnion.AsAny]
type anyBetaServerToolUseBlockCaller interface {
	implBetaServerToolUseBlockCallerUnion()
}

func (BetaDirectCaller) implBetaServerToolUseBlockCallerUnion()             {}
func (BetaServerToolCaller) implBetaServerToolUseBlockCallerUnion()         {}
func (BetaServerToolCaller20260120) implBetaServerToolUseBlockCallerUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaServerToolUseBlockCallerUnion.AsAny().(type) {
//	case anthropic.BetaDirectCaller:
//	case anthropic.BetaServerToolCaller:
//	case anthropic.BetaServerToolCaller20260120:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaServerToolUseBlockCallerUnion) AsAny() anyBetaServerToolUseBlockCaller {
	switch u.Type {
	case "direct":
		return u.AsDirect()
	case "code_execution_20250825":
		return u.AsCodeExecution20250825()
	case "code_execution_20260120":
		return u.AsCodeExecution20260120()
	}
	return nil
}

func (u BetaServerToolUseBlockCallerUnion) AsDirect() (v BetaDirectCaller) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaServerToolUseBlockCallerUnion) AsCodeExecution20250825() (v BetaServerToolCaller) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaServerToolUseBlockCallerUnion) AsCodeExecution20260120() (v BetaServerToolCaller20260120) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaServerToolUseBlockCallerUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaServerToolUseBlockCallerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaServerToolUseBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaServerToolUseBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaServerToolUseBlockParamCallerUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfDirect, u.OfCodeExecution20250825, u.OfCodeExecution20260120)
}
func (u *BetaServerToolUseBlockParamCallerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaServerToolUseBlockParamCallerUnion) asAny() any {
	if !param.IsOmitted(u.OfDirect) {
		return u.OfDirect
	} else if !param.IsOmitted(u.OfCodeExecution20250825) {
		return u.OfCodeExecution20250825
	} else if !param.IsOmitted(u.OfCodeExecution20260120) {
		return u.OfCodeExecution20260120
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaServerToolUseBlockParamCallerUnion) GetType() *string {
	if vt := u.OfDirect; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecution20250825; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecution20260120; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaServerToolUseBlockParamCallerUnion) GetToolID() *string {
	if vt := u.OfCodeExecution20250825; vt != nil {
		return (*string)(&vt.ToolID)
	} else if vt := u.OfCodeExecution20260120; vt != nil {
		return (*string)(&vt.ToolID)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaSignatureDelta) RawJSON() string { return r.JSON.raw }
func (r *BetaSignatureDelta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaSkillParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaSkillParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaStopDetails is implemented by each variant of [BetaStopDetailsUnion] to
// add type safety for the return type of [BetaStopDetailsUnion.AsAny]
type anyBetaStopDetails interface {
	implBetaStopDetailsUnion()
}

func (BetaRefusalStopDetails) implBetaStopDetailsUnion()                    {}
func (BetaPauseStopDetails) implBetaStopDetailsUnion()                      {}
func (BetaMaxTokensStopDetails) implBetaStopDetailsUnion()                  {}
func (BetaServerTimeoutStopDetails) implBetaStopDetailsUnion()              {}
func (BetaEndTurnStopDetails) implBetaStopDetailsUnion()                    {}
func (BetaToolUseStopDetails) implBetaStopDetailsUnion()                    {}
func (BetaStopSequenceStopDetails) implBetaStopDetailsUnion()               {}
func (BetaCompactionStopDetails) implBetaStopDetailsUnion()                 {}
func (BetaModelContextWindowExceededStopDetails) implBetaStopDetailsUnion() {}
func (BetaSchemaEnforcementFailedStopDetails) implBetaStopDetailsUnion()    {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaStopDetailsUnion.AsAny().(type) {
//	case anthropic.BetaRefusalStopDetails:
//	case anthropic.BetaPauseStopDetails:
//	case anthropic.BetaMaxTokensStopDetails:
//	case anthropic.BetaServerTimeoutStopDetails:
//	case anthropic.BetaEndTurnStopDetails:
//	case anthropic.BetaToolUseStopDetails:
//	case anthropic.BetaStopSequenceStopDetails:
//	case anthropic.BetaCompactionStopDetails:
//	case anthropic.BetaModelContextWindowExceededStopDetails:
//	case anthropic.BetaSchemaEnforcementFailedStopDetails:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaStopDetailsUnion) AsAny() anyBetaStopDetails {
	switch u.Type {
	case "refusal":
		return u.AsRefusal()
	case "pause_turn":
		return u.AsPauseTurn()
	case "max_tokens":
		return u.AsMaxTokens()
	case "server_timeout":
		return u.AsServerTimeout()
	case "end_turn":
		return u.AsEndTurn()
	case "tool_use":
		return u.AsToolUse()
	case "stop_sequence":
		return u.AsStopSequence()
	case "compaction":
		return u.AsCompaction()
	case "model_context_window_exceeded":
		return u.AsModelContextWindowExceeded()
	case "schema_enforcement_failed":
		return u.AsSchemaEnforcementFailed()
	}
	return nil
}

func (u BetaStopDetailsUnion) AsRefusal() (v BetaRefusalStopDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaStopDetailsUnion) AsPauseTurn() (v BetaPauseStopDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaStopDetailsUnion) AsMaxTokens() (v BetaMaxTokensStopDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaStopDetailsUnion) AsServerTimeout() (v BetaServerTimeoutStopDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaStopDetailsUnion) AsEndTurn() (v BetaEndTurnStopDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaStopDetailsUnion) AsToolUse() (v BetaToolUseStopDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaStopDetailsUnion) AsStopSequence() (v BetaStopSequenceStopDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaStopDetailsUnion) AsCompaction() (v BetaCompactionStopDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaStopDetailsUnion) AsModelContextWindowExceeded() (v BetaModelContextWindowExceededStopDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaStopDetailsUnion) AsSchemaEnforcementFailed() (v BetaSchemaEnforcementFailedStopDetails) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaStopDetailsUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaStopDetailsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaStopDetailsUnionResumption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaStopDetailsResumption is implemented by each variant of
// [BetaStopDetailsResumptionUnion] to add type safety for the return type of
// [BetaStopDetailsResumptionUnion.AsAny]
type anyBetaStopDetailsResumption interface {
	implBetaStopDetailsResumptionUnion()
}

func (BetaResumptionAvailable) implBetaStopDetailsResumptionUnion()   {}
func (BetaResumptionUnavailable) implBetaStopDetailsResumptionUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaStopDetailsResumptionUnion.AsAny().(type) {
//	case anthropic.BetaResumptionAvailable:
//	case anthropic.BetaResumptionUnavailable:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaStopDetailsResumptionUnion) AsAny() anyBetaStopDetailsResumption {
	switch u.Type {
	case "available":
		return u.AsAvailable()
	case "unavailable":
		return u.AsUnavailable()
	}
	return nil
}

func (u BetaStopDetailsResumptionUnion) AsAvailable() (v BetaResumptionAvailable) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaStopDetailsResumptionUnion) AsUnavailable() (v BetaResumptionUnavailable) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaStopDetailsResumptionUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaStopDetailsResumptionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaStopSequenceStopDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaStopSequenceStopDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaSystemMessageOutputConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaSystemMessageOutputConfigParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaSystemMessageParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaSystemMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaSystemMessageParamContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfText, u.OfToolAddition, u.OfToolRemoval)
}
func (u *BetaSystemMessageParamContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaSystemMessageParamContentUnion) asAny() any {
	if !param.IsOmitted(u.OfText) {
		return u.OfText
	} else if !param.IsOmitted(u.OfToolAddition) {
		return u.OfToolAddition
	} else if !param.IsOmitted(u.OfToolRemoval) {
		return u.OfToolRemoval
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaSystemMessageParamContentUnion) GetText() *string {
	if vt := u.OfText; vt != nil {
		return &vt.Text
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaSystemMessageParamContentUnion) GetCitations() []BetaTextCitationParamUnion {
	if vt := u.OfText; vt != nil {
		return vt.Citations
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaSystemMessageParamContentUnion) GetType() *string {
	if vt := u.OfText; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolAddition; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolRemoval; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's CacheControl property, if present.
func (u BetaSystemMessageParamContentUnion) GetCacheControl() *BetaCacheControlEphemeralParam {
	if vt := u.OfText; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolAddition; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolRemoval; vt != nil {
		return &vt.CacheControl
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaSystemMessageParamContentUnion) GetTool() (res betaSystemMessageParamContentUnionTool) {
	if vt := u.OfToolAddition; vt != nil {
		res.any = vt.Tool.asAny()
	} else if vt := u.OfToolRemoval; vt != nil {
		res.any = vt.Tool.asAny()
	}
	return
}

// Can have the runtime types [*BetaToolChangeToolReferenceParam],
// [*BetaToolChangeMCPToolReferenceParam],
// [*BetaToolChangeMCPToolsetReferenceParam], [*BetaToolChangeToolDefinitionParam]
type betaSystemMessageParamContentUnionTool struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaToolChangeToolReferenceParam:
//	case *anthropic.BetaToolChangeMCPToolReferenceParam:
//	case *anthropic.BetaToolChangeMCPToolsetReferenceParam:
//	case *anthropic.BetaToolChangeToolDefinitionParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaSystemMessageParamContentUnionTool) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaSystemMessageParamContentUnionTool) GetDefinition() *BetaToolUnionParam {
	switch vt := u.any.(type) {
	case *BetaRequestToolAdditionBlockToolUnionParam:
		return vt.GetDefinition()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaSystemMessageParamContentUnionTool) GetName() *string {
	switch vt := u.any.(type) {
	case *BetaRequestToolAdditionBlockToolUnionParam:
		return vt.GetName()
	case *BetaRequestToolRemovalBlockToolUnionParam:
		return vt.GetName()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaSystemMessageParamContentUnionTool) GetType() *string {
	switch vt := u.any.(type) {
	case *BetaRequestToolAdditionBlockToolUnionParam:
		return vt.GetType()
	case *BetaRequestToolRemovalBlockToolUnionParam:
		return vt.GetType()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaSystemMessageParamContentUnionTool) GetServerName() *string {
	switch vt := u.any.(type) {
	case *BetaRequestToolAdditionBlockToolUnionParam:
		return vt.GetServerName()
	case *BetaRequestToolRemovalBlockToolUnionParam:
		return vt.GetServerName()
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaTextBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaTextBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaTextBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaTextBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaTextCitation is implemented by each variant of [BetaTextCitationUnion] to
// add type safety for the return type of [BetaTextCitationUnion.AsAny]
type anyBetaTextCitation interface {
	implBetaTextCitationUnion()
	toParamUnion() BetaTextCitationParamUnion
}

func (BetaCitationCharLocation) implBetaTextCitationUnion()             {}
func (BetaCitationPageLocation) implBetaTextCitationUnion()             {}
func (BetaCitationContentBlockLocation) implBetaTextCitationUnion()     {}
func (BetaCitationsWebSearchResultLocation) implBetaTextCitationUnion() {}
func (BetaCitationSearchResultLocation) implBetaTextCitationUnion()     {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaTextCitationUnion.AsAny().(type) {
//	case anthropic.BetaCitationCharLocation:
//	case anthropic.BetaCitationPageLocation:
//	case anthropic.BetaCitationContentBlockLocation:
//	case anthropic.BetaCitationsWebSearchResultLocation:
//	case anthropic.BetaCitationSearchResultLocation:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaTextCitationUnion) AsAny() anyBetaTextCitation {
	switch u.Type {
	case "char_location":
		return u.AsCharLocation()
	case "page_location":
		return u.AsPageLocation()
	case "content_block_location":
		return u.AsContentBlockLocation()
	case "web_search_result_location":
		return u.AsWebSearchResultLocation()
	case "search_result_location":
		return u.AsSearchResultLocation()
	}
	return nil
}

func (u BetaTextCitationUnion) AsCharLocation() (v BetaCitationCharLocation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaTextCitationUnion) AsPageLocation() (v BetaCitationPageLocation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaTextCitationUnion) AsContentBlockLocation() (v BetaCitationContentBlockLocation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaTextCitationUnion) AsWebSearchResultLocation() (v BetaCitationsWebSearchResultLocation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaTextCitationUnion) AsSearchResultLocation() (v BetaCitationSearchResultLocation) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaTextCitationUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaTextCitationUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaTextCitationParamUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfCharLocation,
		u.OfPageLocation,
		u.OfContentBlockLocation,
		u.OfWebSearchResultLocation,
		u.OfSearchResultLocation)
}
func (u *BetaTextCitationParamUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaTextCitationParamUnion) asAny() any {
	if !param.IsOmitted(u.OfCharLocation) {
		return u.OfCharLocation
	} else if !param.IsOmitted(u.OfPageLocation) {
		return u.OfPageLocation
	} else if !param.IsOmitted(u.OfContentBlockLocation) {
		return u.OfContentBlockLocation
	} else if !param.IsOmitted(u.OfWebSearchResultLocation) {
		return u.OfWebSearchResultLocation
	} else if !param.IsOmitted(u.OfSearchResultLocation) {
		return u.OfSearchResultLocation
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetEndCharIndex() *int64 {
	if vt := u.OfCharLocation; vt != nil {
		return &vt.EndCharIndex
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetStartCharIndex() *int64 {
	if vt := u.OfCharLocation; vt != nil {
		return &vt.StartCharIndex
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetEndPageNumber() *int64 {
	if vt := u.OfPageLocation; vt != nil {
		return &vt.EndPageNumber
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetStartPageNumber() *int64 {
	if vt := u.OfPageLocation; vt != nil {
		return &vt.StartPageNumber
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetEncryptedIndex() *string {
	if vt := u.OfWebSearchResultLocation; vt != nil {
		return &vt.EncryptedIndex
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetURL() *string {
	if vt := u.OfWebSearchResultLocation; vt != nil {
		return &vt.URL
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetSearchResultIndex() *int64 {
	if vt := u.OfSearchResultLocation; vt != nil {
		return &vt.SearchResultIndex
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetSource() *string {
	if vt := u.OfSearchResultLocation; vt != nil {
		return &vt.Source
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetCitedText() *string {
	if vt := u.OfCharLocation; vt != nil {
		return (*string)(&vt.CitedText)
	} else if vt := u.OfPageLocation; vt != nil {
		return (*string)(&vt.CitedText)
	} else if vt := u.OfContentBlockLocation; vt != nil {
		return (*string)(&vt.CitedText)
	} else if vt := u.OfWebSearchResultLocation; vt != nil {
		return (*string)(&vt.CitedText)
	} else if vt := u.OfSearchResultLocation; vt != nil {
		return (*string)(&vt.CitedText)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetDocumentIndex() *int64 {
	if vt := u.OfCharLocation; vt != nil {
		return (*int64)(&vt.DocumentIndex)
	} else if vt := u.OfPageLocation; vt != nil {
		return (*int64)(&vt.DocumentIndex)
	} else if vt := u.OfContentBlockLocation; vt != nil {
		return (*int64)(&vt.DocumentIndex)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetDocumentTitle() *string {
	if vt := u.OfCharLocation; vt != nil && vt.DocumentTitle.Valid() {
		return &vt.DocumentTitle.Value
	} else if vt := u.OfPageLocation; vt != nil && vt.DocumentTitle.Valid() {
		return &vt.DocumentTitle.Value
	} else if vt := u.OfContentBlockLocation; vt != nil && vt.DocumentTitle.Valid() {
		return &vt.DocumentTitle.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetType() *string {
	if vt := u.OfCharLocation; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfPageLocation; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfContentBlockLocation; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebSearchResultLocation; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfSearchResultLocation; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetEndBlockIndex() *int64 {
	if vt := u.OfContentBlockLocation; vt != nil {
		return (*int64)(&vt.EndBlockIndex)
	} else if vt := u.OfSearchResultLocation; vt != nil {
		return (*int64)(&vt.EndBlockIndex)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetStartBlockIndex() *int64 {
	if vt := u.OfContentBlockLocation; vt != nil {
		return (*int64)(&vt.StartBlockIndex)
	} else if vt := u.OfSearchResultLocation; vt != nil {
		return (*int64)(&vt.StartBlockIndex)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextCitationParamUnion) GetTitle() *string {
	if vt := u.OfWebSearchResultLocation; vt != nil && vt.Title.Valid() {
		return &vt.Title.Value
	} else if vt := u.OfSearchResultLocation; vt != nil && vt.Title.Valid() {
		return &vt.Title.Value
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaTextDelta) RawJSON() string { return r.JSON.raw }
func (r *BetaTextDelta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaTextEditorCodeExecutionCreateResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaTextEditorCodeExecutionCreateResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaTextEditorCodeExecutionCreateResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaTextEditorCodeExecutionCreateResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaTextEditorCodeExecutionStrReplaceResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaTextEditorCodeExecutionStrReplaceResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaTextEditorCodeExecutionStrReplaceResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaTextEditorCodeExecutionStrReplaceResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaTextEditorCodeExecutionToolResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaTextEditorCodeExecutionToolResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaTextEditorCodeExecutionToolResultBlockContentUnion) AsResponseTextEditorCodeExecutionToolResultError() (v BetaTextEditorCodeExecutionToolResultErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaTextEditorCodeExecutionToolResultBlockContentUnion) AsResponseTextEditorCodeExecutionViewResultBlock() (v BetaTextEditorCodeExecutionViewResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaTextEditorCodeExecutionToolResultBlockContentUnion) AsResponseTextEditorCodeExecutionCreateResultBlock() (v BetaTextEditorCodeExecutionCreateResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaTextEditorCodeExecutionToolResultBlockContentUnion) AsResponseTextEditorCodeExecutionStrReplaceResultBlock() (v BetaTextEditorCodeExecutionStrReplaceResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaTextEditorCodeExecutionToolResultBlockContentUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaTextEditorCodeExecutionToolResultBlockContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaTextEditorCodeExecutionToolResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaTextEditorCodeExecutionToolResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfRequestTextEditorCodeExecutionToolResultError, u.OfRequestTextEditorCodeExecutionViewResultBlock, u.OfRequestTextEditorCodeExecutionCreateResultBlock, u.OfRequestTextEditorCodeExecutionStrReplaceResultBlock)
}
func (u *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) asAny() any {
	if !param.IsOmitted(u.OfRequestTextEditorCodeExecutionToolResultError) {
		return u.OfRequestTextEditorCodeExecutionToolResultError
	} else if !param.IsOmitted(u.OfRequestTextEditorCodeExecutionViewResultBlock) {
		return u.OfRequestTextEditorCodeExecutionViewResultBlock
	} else if !param.IsOmitted(u.OfRequestTextEditorCodeExecutionCreateResultBlock) {
		return u.OfRequestTextEditorCodeExecutionCreateResultBlock
	} else if !param.IsOmitted(u.OfRequestTextEditorCodeExecutionStrReplaceResultBlock) {
		return u.OfRequestTextEditorCodeExecutionStrReplaceResultBlock
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetErrorCode() *string {
	if vt := u.OfRequestTextEditorCodeExecutionToolResultError; vt != nil {
		return (*string)(&vt.ErrorCode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetErrorMessage() *string {
	if vt := u.OfRequestTextEditorCodeExecutionToolResultError; vt != nil && vt.ErrorMessage.Valid() {
		return &vt.ErrorMessage.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetContent() *string {
	if vt := u.OfRequestTextEditorCodeExecutionViewResultBlock; vt != nil {
		return &vt.Content
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetFileType() *string {
	if vt := u.OfRequestTextEditorCodeExecutionViewResultBlock; vt != nil {
		return (*string)(&vt.FileType)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetNumLines() *int64 {
	if vt := u.OfRequestTextEditorCodeExecutionViewResultBlock; vt != nil && vt.NumLines.Valid() {
		return &vt.NumLines.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetStartLine() *int64 {
	if vt := u.OfRequestTextEditorCodeExecutionViewResultBlock; vt != nil && vt.StartLine.Valid() {
		return &vt.StartLine.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetTotalLines() *int64 {
	if vt := u.OfRequestTextEditorCodeExecutionViewResultBlock; vt != nil && vt.TotalLines.Valid() {
		return &vt.TotalLines.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetIsFileUpdate() *bool {
	if vt := u.OfRequestTextEditorCodeExecutionCreateResultBlock; vt != nil {
		return &vt.IsFileUpdate
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetLines() []string {
	if vt := u.OfRequestTextEditorCodeExecutionStrReplaceResultBlock; vt != nil {
		return vt.Lines
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetNewLines() *int64 {
	if vt := u.OfRequestTextEditorCodeExecutionStrReplaceResultBlock; vt != nil && vt.NewLines.Valid() {
		return &vt.NewLines.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetNewStart() *int64 {
	if vt := u.OfRequestTextEditorCodeExecutionStrReplaceResultBlock; vt != nil && vt.NewStart.Valid() {
		return &vt.NewStart.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetOldLines() *int64 {
	if vt := u.OfRequestTextEditorCodeExecutionStrReplaceResultBlock; vt != nil && vt.OldLines.Valid() {
		return &vt.OldLines.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetOldStart() *int64 {
	if vt := u.OfRequestTextEditorCodeExecutionStrReplaceResultBlock; vt != nil && vt.OldStart.Valid() {
		return &vt.OldStart.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaTextEditorCodeExecutionToolResultBlockParamContentUnion) GetType() *string {
	if vt := u.OfRequestTextEditorCodeExecutionToolResultError; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfRequestTextEditorCodeExecutionViewResultBlock; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfRequestTextEditorCodeExecutionCreateResultBlock; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfRequestTextEditorCodeExecutionStrReplaceResultBlock; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaTextEditorCodeExecutionToolResultErrorObject) RawJSON() string { return r.JSON.raw }
func (r *BetaTextEditorCodeExecutionToolResultErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaTextEditorCodeExecutionToolResultErrorParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaTextEditorCodeExecutionToolResultErrorParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaTextEditorCodeExecutionViewResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaTextEditorCodeExecutionViewResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaTextEditorCodeExecutionViewResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaTextEditorCodeExecutionViewResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaThinkingBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaThinkingBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaThinkingBlockBindingParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaThinkingBlockBindingParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaThinkingBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaThinkingBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaThinkingConfigAdaptiveParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaThinkingConfigAdaptiveParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaThinkingConfigBetweenToolsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaThinkingConfigBetweenToolsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaThinkingConfigDisabledParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaThinkingConfigDisabledParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaThinkingConfigEnabledParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaThinkingConfigEnabledParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaThinkingConfigParamUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfEnabled, u.OfDisabled, u.OfBetweenTools, u.OfAdaptive)
}
func (u *BetaThinkingConfigParamUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaThinkingConfigParamUnion) asAny() any {
	if !param.IsOmitted(u.OfEnabled) {
		return u.OfEnabled
	} else if !param.IsOmitted(u.OfDisabled) {
		return u.OfDisabled
	} else if !param.IsOmitted(u.OfBetweenTools) {
		return u.OfBetweenTools
	} else if !param.IsOmitted(u.OfAdaptive) {
		return u.OfAdaptive
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaThinkingConfigParamUnion) GetBudgetTokens() *int64 {
	if vt := u.OfEnabled; vt != nil {
		return &vt.BudgetTokens
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaThinkingConfigParamUnion) GetType() *string {
	if vt := u.OfEnabled; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfDisabled; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfBetweenTools; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfAdaptive; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaThinkingConfigParamUnion) GetDisplay() *string {
	if vt := u.OfEnabled; vt != nil {
		return (*string)(&vt.Display)
	} else if vt := u.OfAdaptive; vt != nil {
		return (*string)(&vt.Display)
	}
	return nil
}

// Returns a pointer to the underlying variant's BlockBinding property, if present.
func (u BetaThinkingConfigParamUnion) GetBlockBinding() *BetaThinkingBlockBindingParam {
	if vt := u.OfEnabled; vt != nil {
		return &vt.BlockBinding
	} else if vt := u.OfAdaptive; vt != nil {
		return &vt.BlockBinding
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaThinkingDelta) RawJSON() string { return r.JSON.raw }
func (r *BetaThinkingDelta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaThinkingDroppedInputTransformation) RawJSON() string { return r.JSON.raw }
func (r *BetaThinkingDroppedInputTransformation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaThinkingMismatchAllowedInputTransformation) RawJSON() string { return r.JSON.raw }
func (r *BetaThinkingMismatchAllowedInputTransformation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaThinkingTurnsParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaThinkingTurnsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaThreadContinueParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaThreadContinueParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaThreadCreateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaThreadCreateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaTokenTaskBudgetParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaTokenTaskBudgetParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolInputSchemaParam) MarshalJSON() (data []byte, err error) {
	type shadow BetaToolInputSchemaParam
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *BetaToolInputSchemaParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolBash20241022) RawJSON() string { return r.JSON.raw }
func (r *BetaToolBash20241022) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaToolBash20241022 to a BetaToolBash20241022Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaToolBash20241022Param.Overrides()
func (r BetaToolBash20241022) ToParam() BetaToolBash20241022Param {
	return param.Override[BetaToolBash20241022Param](json.RawMessage(r.RawJSON()))
}

func (r BetaToolBash20241022Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolBash20241022Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolBash20250124) RawJSON() string { return r.JSON.raw }
func (r *BetaToolBash20250124) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaToolBash20250124 to a BetaToolBash20250124Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaToolBash20250124Param.Overrides()
func (r BetaToolBash20250124) ToParam() BetaToolBash20250124Param {
	return param.Override[BetaToolBash20250124Param](json.RawMessage(r.RawJSON()))
}

func (r BetaToolBash20250124Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolBash20250124Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolChangeMCPToolReferenceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolChangeMCPToolReferenceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolChangeMCPToolsetReferenceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolChangeMCPToolsetReferenceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolChangeToolDefinition) RawJSON() string { return r.JSON.raw }
func (r *BetaToolChangeToolDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolChangeToolDefinitionParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolChangeToolDefinitionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolChangeToolReferenceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolChangeToolReferenceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaToolChoiceUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfAuto, u.OfAny, u.OfTool, u.OfNone)
}
func (u *BetaToolChoiceUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaToolChoiceUnionParam) asAny() any {
	if !param.IsOmitted(u.OfAuto) {
		return u.OfAuto
	} else if !param.IsOmitted(u.OfAny) {
		return u.OfAny
	} else if !param.IsOmitted(u.OfTool) {
		return u.OfTool
	} else if !param.IsOmitted(u.OfNone) {
		return u.OfNone
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolChoiceUnionParam) GetName() *string {
	if vt := u.OfTool; vt != nil {
		return &vt.Name
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolChoiceUnionParam) GetType() *string {
	if vt := u.OfAuto; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfAny; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfTool; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfNone; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolChoiceUnionParam) GetDisableParallelToolUse() *bool {
	if vt := u.OfAuto; vt != nil && vt.DisableParallelToolUse.Valid() {
		return &vt.DisableParallelToolUse.Value
	} else if vt := u.OfAny; vt != nil && vt.DisableParallelToolUse.Valid() {
		return &vt.DisableParallelToolUse.Value
	} else if vt := u.OfTool; vt != nil && vt.DisableParallelToolUse.Valid() {
		return &vt.DisableParallelToolUse.Value
	}
	return nil
}

func (r BetaToolChoiceAnyParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolChoiceAnyParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolChoiceAutoParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolChoiceAutoParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolChoiceNoneParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolChoiceNoneParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolChoiceToolParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolChoiceToolParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolComputerUse20241022) RawJSON() string { return r.JSON.raw }
func (r *BetaToolComputerUse20241022) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaToolComputerUse20241022 to a
// BetaToolComputerUse20241022Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaToolComputerUse20241022Param.Overrides()
func (r BetaToolComputerUse20241022) ToParam() BetaToolComputerUse20241022Param {
	return param.Override[BetaToolComputerUse20241022Param](json.RawMessage(r.RawJSON()))
}

func (r BetaToolComputerUse20241022Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolComputerUse20241022Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolComputerUse20250124) RawJSON() string { return r.JSON.raw }
func (r *BetaToolComputerUse20250124) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaToolComputerUse20250124 to a
// BetaToolComputerUse20250124Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaToolComputerUse20250124Param.Overrides()
func (r BetaToolComputerUse20250124) ToParam() BetaToolComputerUse20250124Param {
	return param.Override[BetaToolComputerUse20250124Param](json.RawMessage(r.RawJSON()))
}

func (r BetaToolComputerUse20250124Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolComputerUse20250124Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolComputerUse20251124) RawJSON() string { return r.JSON.raw }
func (r *BetaToolComputerUse20251124) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaToolComputerUse20251124 to a
// BetaToolComputerUse20251124Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaToolComputerUse20251124Param.Overrides()
func (r BetaToolComputerUse20251124) ToParam() BetaToolComputerUse20251124Param {
	return param.Override[BetaToolComputerUse20251124Param](json.RawMessage(r.RawJSON()))
}

func (r BetaToolComputerUse20251124Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolComputerUse20251124Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolReferenceBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaToolReferenceBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolReferenceBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolReferenceBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaToolResultBlockParamContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfText,
		u.OfImage,
		u.OfSearchResult,
		u.OfDocument,
		u.OfToolReference,
		u.OfBrowserState)
}
func (u *BetaToolResultBlockParamContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaToolResultBlockParamContentUnion) asAny() any {
	if !param.IsOmitted(u.OfText) {
		return u.OfText
	} else if !param.IsOmitted(u.OfImage) {
		return u.OfImage
	} else if !param.IsOmitted(u.OfSearchResult) {
		return u.OfSearchResult
	} else if !param.IsOmitted(u.OfDocument) {
		return u.OfDocument
	} else if !param.IsOmitted(u.OfToolReference) {
		return u.OfToolReference
	} else if !param.IsOmitted(u.OfBrowserState) {
		return u.OfBrowserState
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolResultBlockParamContentUnion) GetText() *string {
	if vt := u.OfText; vt != nil {
		return &vt.Text
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolResultBlockParamContentUnion) GetTransformations() *BetaImageTransformationsParam {
	if vt := u.OfImage; vt != nil {
		return &vt.Transformations
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolResultBlockParamContentUnion) GetContent() []BetaTextBlockParam {
	if vt := u.OfSearchResult; vt != nil {
		return vt.Content
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolResultBlockParamContentUnion) GetContext() *string {
	if vt := u.OfDocument; vt != nil && vt.Context.Valid() {
		return &vt.Context.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolResultBlockParamContentUnion) GetToolName() *string {
	if vt := u.OfToolReference; vt != nil {
		return &vt.ToolName
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolResultBlockParamContentUnion) GetTabs() []BetaBrowserStateTabEntryParam {
	if vt := u.OfBrowserState; vt != nil {
		return vt.Tabs
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolResultBlockParamContentUnion) GetStateChanges() []BetaBrowserStateChangeUnionParam {
	if vt := u.OfBrowserState; vt != nil {
		return vt.StateChanges
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolResultBlockParamContentUnion) GetType() *string {
	if vt := u.OfText; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfImage; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfSearchResult; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfDocument; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolReference; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfBrowserState; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolResultBlockParamContentUnion) GetTitle() *string {
	if vt := u.OfSearchResult; vt != nil {
		return (*string)(&vt.Title)
	} else if vt := u.OfDocument; vt != nil && vt.Title.Valid() {
		return &vt.Title.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's CacheControl property, if present.
func (u BetaToolResultBlockParamContentUnion) GetCacheControl() *BetaCacheControlEphemeralParam {
	if vt := u.OfText; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfImage; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfSearchResult; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfDocument; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolReference; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfBrowserState; vt != nil {
		return &vt.CacheControl
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaToolResultBlockParamContentUnion) GetCitations() (res betaToolResultBlockParamContentUnionCitations) {
	if vt := u.OfText; vt != nil {
		res.any = &vt.Citations
	} else if vt := u.OfSearchResult; vt != nil {
		res.any = &vt.Citations
	} else if vt := u.OfDocument; vt != nil {
		res.any = &vt.Citations
	}
	return
}

// Can have the runtime types [*[]BetaTextCitationParamUnion],
// [*BetaCitationsConfigParam]
type betaToolResultBlockParamContentUnionCitations struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *[]anthropic.BetaTextCitationParamUnion:
//	case *anthropic.BetaCitationsConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolResultBlockParamContentUnionCitations) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolResultBlockParamContentUnionCitations) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaCitationsConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaToolResultBlockParamContentUnion) GetSource() (res betaToolResultBlockParamContentUnionSource) {
	if vt := u.OfImage; vt != nil {
		res.any = vt.Source.asAny()
	} else if vt := u.OfSearchResult; vt != nil {
		res.any = &vt.Source
	} else if vt := u.OfDocument; vt != nil {
		res.any = vt.Source.asAny()
	}
	return
}

// Can have the runtime types [*BetaBase64ImageSourceParam],
// [*BetaURLImageSourceParam], [*BetaFileImageSourceParam], [*string],
// [*BetaBase64PDFSourceParam], [*BetaPlainTextSourceParam],
// [*BetaContentBlockSourceParam], [*BetaURLPDFSourceParam],
// [*BetaFileDocumentSourceParam]
type betaToolResultBlockParamContentUnionSource struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBase64ImageSourceParam:
//	case *anthropic.BetaURLImageSourceParam:
//	case *anthropic.BetaFileImageSourceParam:
//	case *string:
//	case *anthropic.BetaBase64PDFSourceParam:
//	case *anthropic.BetaPlainTextSourceParam:
//	case *anthropic.BetaContentBlockSourceParam:
//	case *anthropic.BetaURLPDFSourceParam:
//	case *anthropic.BetaFileDocumentSourceParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolResultBlockParamContentUnionSource) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolResultBlockParamContentUnionSource) GetContent() *BetaContentBlockSourceContentUnionParam {
	switch vt := u.any.(type) {
	case *BetaRequestDocumentBlockSourceUnionParam:
		return vt.GetContent()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolResultBlockParamContentUnionSource) GetData() *string {
	switch vt := u.any.(type) {
	case *BetaImageBlockParamSourceUnion:
		return vt.GetData()
	case *BetaRequestDocumentBlockSourceUnionParam:
		return vt.GetData()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolResultBlockParamContentUnionSource) GetMediaType() *string {
	switch vt := u.any.(type) {
	case *BetaImageBlockParamSourceUnion:
		return vt.GetMediaType()
	case *BetaRequestDocumentBlockSourceUnionParam:
		return vt.GetMediaType()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolResultBlockParamContentUnionSource) GetType() *string {
	switch vt := u.any.(type) {
	case *BetaImageBlockParamSourceUnion:
		return vt.GetType()
	case *BetaRequestDocumentBlockSourceUnionParam:
		return vt.GetType()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolResultBlockParamContentUnionSource) GetURL() *string {
	switch vt := u.any.(type) {
	case *BetaImageBlockParamSourceUnion:
		return vt.GetURL()
	case *BetaRequestDocumentBlockSourceUnionParam:
		return vt.GetURL()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolResultBlockParamContentUnionSource) GetFileID() *string {
	switch vt := u.any.(type) {
	case *BetaImageBlockParamSourceUnion:
		return vt.GetFileID()
	case *BetaRequestDocumentBlockSourceUnionParam:
		return vt.GetFileID()
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaToolSearchToolBm25_20251119) RawJSON() string { return r.JSON.raw }
func (r *BetaToolSearchToolBm25_20251119) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaToolSearchToolBm25_20251119 to a
// BetaToolSearchToolBm25_20251119Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaToolSearchToolBm25_20251119Param.Overrides()
func (r BetaToolSearchToolBm25_20251119) ToParam() BetaToolSearchToolBm25_20251119Param {
	return param.Override[BetaToolSearchToolBm25_20251119Param](json.RawMessage(r.RawJSON()))
}

func (r BetaToolSearchToolBm25_20251119Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolSearchToolBm25_20251119Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolSearchToolRegex20251119) RawJSON() string { return r.JSON.raw }
func (r *BetaToolSearchToolRegex20251119) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaToolSearchToolRegex20251119 to a
// BetaToolSearchToolRegex20251119Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaToolSearchToolRegex20251119Param.Overrides()
func (r BetaToolSearchToolRegex20251119) ToParam() BetaToolSearchToolRegex20251119Param {
	return param.Override[BetaToolSearchToolRegex20251119Param](json.RawMessage(r.RawJSON()))
}

func (r BetaToolSearchToolRegex20251119Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolSearchToolRegex20251119Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolSearchToolResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaToolSearchToolResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaToolSearchToolResultBlockContentUnion) AsResponseToolSearchToolResultError() (v BetaToolSearchToolResultErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaToolSearchToolResultBlockContentUnion) AsResponseToolSearchToolSearchResultBlock() (v BetaToolSearchToolSearchResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaToolSearchToolResultBlockContentUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaToolSearchToolResultBlockContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolSearchToolResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolSearchToolResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaToolSearchToolResultBlockParamContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfRequestToolSearchToolResultError, u.OfRequestToolSearchToolSearchResultBlock)
}
func (u *BetaToolSearchToolResultBlockParamContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaToolSearchToolResultBlockParamContentUnion) asAny() any {
	if !param.IsOmitted(u.OfRequestToolSearchToolResultError) {
		return u.OfRequestToolSearchToolResultError
	} else if !param.IsOmitted(u.OfRequestToolSearchToolSearchResultBlock) {
		return u.OfRequestToolSearchToolSearchResultBlock
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolSearchToolResultBlockParamContentUnion) GetErrorCode() *string {
	if vt := u.OfRequestToolSearchToolResultError; vt != nil {
		return (*string)(&vt.ErrorCode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolSearchToolResultBlockParamContentUnion) GetErrorMessage() *string {
	if vt := u.OfRequestToolSearchToolResultError; vt != nil && vt.ErrorMessage.Valid() {
		return &vt.ErrorMessage.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolSearchToolResultBlockParamContentUnion) GetToolReferences() []BetaToolReferenceBlockParam {
	if vt := u.OfRequestToolSearchToolSearchResultBlock; vt != nil {
		return vt.ToolReferences
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolSearchToolResultBlockParamContentUnion) GetType() *string {
	if vt := u.OfRequestToolSearchToolResultError; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfRequestToolSearchToolSearchResultBlock; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaToolSearchToolResultErrorObject) RawJSON() string { return r.JSON.raw }
func (r *BetaToolSearchToolResultErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolSearchToolResultErrorParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolSearchToolResultErrorParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolSearchToolSearchResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaToolSearchToolSearchResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolSearchToolSearchResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolSearchToolSearchResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolTextEditor20241022) RawJSON() string { return r.JSON.raw }
func (r *BetaToolTextEditor20241022) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaToolTextEditor20241022 to a
// BetaToolTextEditor20241022Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaToolTextEditor20241022Param.Overrides()
func (r BetaToolTextEditor20241022) ToParam() BetaToolTextEditor20241022Param {
	return param.Override[BetaToolTextEditor20241022Param](json.RawMessage(r.RawJSON()))
}

func (r BetaToolTextEditor20241022Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolTextEditor20241022Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolTextEditor20250124) RawJSON() string { return r.JSON.raw }
func (r *BetaToolTextEditor20250124) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaToolTextEditor20250124 to a
// BetaToolTextEditor20250124Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaToolTextEditor20250124Param.Overrides()
func (r BetaToolTextEditor20250124) ToParam() BetaToolTextEditor20250124Param {
	return param.Override[BetaToolTextEditor20250124Param](json.RawMessage(r.RawJSON()))
}

func (r BetaToolTextEditor20250124Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolTextEditor20250124Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolTextEditor20250429) RawJSON() string { return r.JSON.raw }
func (r *BetaToolTextEditor20250429) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaToolTextEditor20250429 to a
// BetaToolTextEditor20250429Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaToolTextEditor20250429Param.Overrides()
func (r BetaToolTextEditor20250429) ToParam() BetaToolTextEditor20250429Param {
	return param.Override[BetaToolTextEditor20250429Param](json.RawMessage(r.RawJSON()))
}

func (r BetaToolTextEditor20250429Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolTextEditor20250429Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolTextEditor20250728) RawJSON() string { return r.JSON.raw }
func (r *BetaToolTextEditor20250728) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaToolTextEditor20250728 to a
// BetaToolTextEditor20250728Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaToolTextEditor20250728Param.Overrides()
func (r BetaToolTextEditor20250728) ToParam() BetaToolTextEditor20250728Param {
	return param.Override[BetaToolTextEditor20250728Param](json.RawMessage(r.RawJSON()))
}

func (r BetaToolTextEditor20250728Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolTextEditor20250728Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaToolUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfTool,
		u.OfBashTool20241022,
		u.OfBashTool20250124,
		u.OfCodeExecutionTool20250522,
		u.OfCodeExecutionTool20250825,
		u.OfCodeExecutionTool20260120,
		u.OfCodeExecutionTool20260521,
		u.OfBrowserToolset20260801,
		u.OfComputerUseTool20241022,
		u.OfMemoryTool20250818,
		u.OfComputerUseTool20250124,
		u.OfTextEditor20241022,
		u.OfComputerUseTool20251124,
		u.OfComputerToolset20260801,
		u.OfTextEditor20250124,
		u.OfTextEditor20250429,
		u.OfTextEditor20250728,
		u.OfWebSearchTool20250305,
		u.OfWebFetchTool20250910,
		u.OfWebSearchTool20260209,
		u.OfWebFetchTool20260209,
		u.OfWebFetchTool20260309,
		u.OfWebSearchTool20260318,
		u.OfWebFetchTool20260318,
		u.OfAdvisorTool20260301,
		u.OfToolSearchToolBm25_20251119,
		u.OfToolSearchToolRegex20251119,
		u.OfMCPToolset,
		u.OfWaitTool20261101)
}
func (u *BetaToolUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaToolUnionParam) asAny() any {
	if !param.IsOmitted(u.OfTool) {
		return u.OfTool
	} else if !param.IsOmitted(u.OfBashTool20241022) {
		return u.OfBashTool20241022
	} else if !param.IsOmitted(u.OfBashTool20250124) {
		return u.OfBashTool20250124
	} else if !param.IsOmitted(u.OfCodeExecutionTool20250522) {
		return u.OfCodeExecutionTool20250522
	} else if !param.IsOmitted(u.OfCodeExecutionTool20250825) {
		return u.OfCodeExecutionTool20250825
	} else if !param.IsOmitted(u.OfCodeExecutionTool20260120) {
		return u.OfCodeExecutionTool20260120
	} else if !param.IsOmitted(u.OfCodeExecutionTool20260521) {
		return u.OfCodeExecutionTool20260521
	} else if !param.IsOmitted(u.OfBrowserToolset20260801) {
		return u.OfBrowserToolset20260801
	} else if !param.IsOmitted(u.OfComputerUseTool20241022) {
		return u.OfComputerUseTool20241022
	} else if !param.IsOmitted(u.OfMemoryTool20250818) {
		return u.OfMemoryTool20250818
	} else if !param.IsOmitted(u.OfComputerUseTool20250124) {
		return u.OfComputerUseTool20250124
	} else if !param.IsOmitted(u.OfTextEditor20241022) {
		return u.OfTextEditor20241022
	} else if !param.IsOmitted(u.OfComputerUseTool20251124) {
		return u.OfComputerUseTool20251124
	} else if !param.IsOmitted(u.OfComputerToolset20260801) {
		return u.OfComputerToolset20260801
	} else if !param.IsOmitted(u.OfTextEditor20250124) {
		return u.OfTextEditor20250124
	} else if !param.IsOmitted(u.OfTextEditor20250429) {
		return u.OfTextEditor20250429
	} else if !param.IsOmitted(u.OfTextEditor20250728) {
		return u.OfTextEditor20250728
	} else if !param.IsOmitted(u.OfWebSearchTool20250305) {
		return u.OfWebSearchTool20250305
	} else if !param.IsOmitted(u.OfWebFetchTool20250910) {
		return u.OfWebFetchTool20250910
	} else if !param.IsOmitted(u.OfWebSearchTool20260209) {
		return u.OfWebSearchTool20260209
	} else if !param.IsOmitted(u.OfWebFetchTool20260209) {
		return u.OfWebFetchTool20260209
	} else if !param.IsOmitted(u.OfWebFetchTool20260309) {
		return u.OfWebFetchTool20260309
	} else if !param.IsOmitted(u.OfWebSearchTool20260318) {
		return u.OfWebSearchTool20260318
	} else if !param.IsOmitted(u.OfWebFetchTool20260318) {
		return u.OfWebFetchTool20260318
	} else if !param.IsOmitted(u.OfAdvisorTool20260301) {
		return u.OfAdvisorTool20260301
	} else if !param.IsOmitted(u.OfToolSearchToolBm25_20251119) {
		return u.OfToolSearchToolBm25_20251119
	} else if !param.IsOmitted(u.OfToolSearchToolRegex20251119) {
		return u.OfToolSearchToolRegex20251119
	} else if !param.IsOmitted(u.OfMCPToolset) {
		return u.OfMCPToolset
	} else if !param.IsOmitted(u.OfWaitTool20261101) {
		return u.OfWaitTool20261101
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetInputSchema() *BetaToolInputSchemaParam {
	if vt := u.OfTool; vt != nil {
		return &vt.InputSchema
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetDescription() *string {
	if vt := u.OfTool; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetEagerInputStreaming() *bool {
	if vt := u.OfTool; vt != nil && vt.EagerInputStreaming.Valid() {
		return &vt.EagerInputStreaming.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetEnableZoom() *bool {
	if vt := u.OfComputerUseTool20251124; vt != nil && vt.EnableZoom.Valid() {
		return &vt.EnableZoom.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetMaxCharacters() *int64 {
	if vt := u.OfTextEditor20250728; vt != nil && vt.MaxCharacters.Valid() {
		return &vt.MaxCharacters.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetModel() *Model {
	if vt := u.OfAdvisorTool20260301; vt != nil {
		return &vt.Model
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetCaching() *BetaCacheControlEphemeralParam {
	if vt := u.OfAdvisorTool20260301; vt != nil {
		return &vt.Caching
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetMaxTokens() *int64 {
	if vt := u.OfAdvisorTool20260301; vt != nil && vt.MaxTokens.Valid() {
		return &vt.MaxTokens.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetMCPServerName() *string {
	if vt := u.OfMCPToolset; vt != nil {
		return &vt.MCPServerName
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetDefaultConfig() *BetaMCPToolDefaultConfigParam {
	if vt := u.OfMCPToolset; vt != nil {
		return &vt.DefaultConfig
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetTools() []BetaMCPToolParam {
	if vt := u.OfMCPToolset; vt != nil {
		return vt.Tools
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetMaxWaitSeconds() *int64 {
	if vt := u.OfWaitTool20261101; vt != nil && vt.MaxWaitSeconds.Valid() {
		return &vt.MaxWaitSeconds.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetName() *string {
	if vt := u.OfTool; vt != nil {
		return (*string)(&vt.Name)
	} else if vt := u.OfBashTool20241022; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfBashTool20250124; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfCodeExecutionTool20250522; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfCodeExecutionTool20250825; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfCodeExecutionTool20260120; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfCodeExecutionTool20260521; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfComputerUseTool20241022; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfMemoryTool20250818; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfTextEditor20241022; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfTextEditor20250124; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfTextEditor20250429; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfTextEditor20250728; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebSearchTool20250305; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebFetchTool20250910; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfAdvisorTool20260301; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfToolSearchToolBm25_20251119; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfToolSearchToolRegex20251119; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWaitTool20261101; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetDeferLoading() *bool {
	if vt := u.OfTool; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfBashTool20241022; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfBashTool20250124; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfCodeExecutionTool20250522; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfCodeExecutionTool20250825; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfCodeExecutionTool20260120; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfCodeExecutionTool20260521; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfComputerUseTool20241022; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfMemoryTool20250818; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfComputerUseTool20250124; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfTextEditor20241022; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfComputerUseTool20251124; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfTextEditor20250124; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfTextEditor20250429; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfTextEditor20250728; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebSearchTool20250305; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebFetchTool20250910; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebSearchTool20260209; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebFetchTool20260209; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebFetchTool20260309; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebSearchTool20260318; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebFetchTool20260318; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfAdvisorTool20260301; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfToolSearchToolBm25_20251119; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfToolSearchToolRegex20251119; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetStrict() *bool {
	if vt := u.OfTool; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfBashTool20241022; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfBashTool20250124; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfCodeExecutionTool20250522; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfCodeExecutionTool20250825; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfCodeExecutionTool20260120; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfCodeExecutionTool20260521; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfComputerUseTool20241022; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfMemoryTool20250818; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfComputerUseTool20250124; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfTextEditor20241022; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfComputerUseTool20251124; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfTextEditor20250124; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfTextEditor20250429; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfTextEditor20250728; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebSearchTool20250305; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebFetchTool20250910; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebSearchTool20260209; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebFetchTool20260209; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebFetchTool20260309; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebSearchTool20260318; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebFetchTool20260318; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfAdvisorTool20260301; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfToolSearchToolBm25_20251119; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfToolSearchToolRegex20251119; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetType() *string {
	if vt := u.OfTool; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfBashTool20241022; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfBashTool20250124; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecutionTool20250522; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecutionTool20250825; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecutionTool20260120; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecutionTool20260521; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfBrowserToolset20260801; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfComputerUseTool20241022; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfMemoryTool20250818; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfTextEditor20241022; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfComputerToolset20260801; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfTextEditor20250124; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfTextEditor20250429; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfTextEditor20250728; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebSearchTool20250305; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebFetchTool20250910; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfAdvisorTool20260301; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolSearchToolBm25_20251119; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfToolSearchToolRegex20251119; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfMCPToolset; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWaitTool20261101; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetDisplayHeightPx() *int64 {
	if vt := u.OfComputerUseTool20241022; vt != nil {
		return (*int64)(&vt.DisplayHeightPx)
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return (*int64)(&vt.DisplayHeightPx)
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return (*int64)(&vt.DisplayHeightPx)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetDisplayWidthPx() *int64 {
	if vt := u.OfComputerUseTool20241022; vt != nil {
		return (*int64)(&vt.DisplayWidthPx)
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return (*int64)(&vt.DisplayWidthPx)
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return (*int64)(&vt.DisplayWidthPx)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetDisplayNumber() *int64 {
	if vt := u.OfComputerUseTool20241022; vt != nil && vt.DisplayNumber.Valid() {
		return &vt.DisplayNumber.Value
	} else if vt := u.OfComputerUseTool20250124; vt != nil && vt.DisplayNumber.Valid() {
		return &vt.DisplayNumber.Value
	} else if vt := u.OfComputerUseTool20251124; vt != nil && vt.DisplayNumber.Valid() {
		return &vt.DisplayNumber.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetMaxUses() *int64 {
	if vt := u.OfWebSearchTool20250305; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfWebFetchTool20250910; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfWebSearchTool20260209; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfWebFetchTool20260209; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfWebFetchTool20260309; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfWebSearchTool20260318; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfWebFetchTool20260318; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfAdvisorTool20260301; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetMaxContentTokens() *int64 {
	if vt := u.OfWebFetchTool20250910; vt != nil && vt.MaxContentTokens.Valid() {
		return &vt.MaxContentTokens.Value
	} else if vt := u.OfWebFetchTool20260209; vt != nil && vt.MaxContentTokens.Valid() {
		return &vt.MaxContentTokens.Value
	} else if vt := u.OfWebFetchTool20260309; vt != nil && vt.MaxContentTokens.Valid() {
		return &vt.MaxContentTokens.Value
	} else if vt := u.OfWebFetchTool20260318; vt != nil && vt.MaxContentTokens.Valid() {
		return &vt.MaxContentTokens.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetUseCache() *bool {
	if vt := u.OfWebFetchTool20260309; vt != nil && vt.UseCache.Valid() {
		return &vt.UseCache.Value
	} else if vt := u.OfWebFetchTool20260318; vt != nil && vt.UseCache.Valid() {
		return &vt.UseCache.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUnionParam) GetResponseInclusion() *string {
	if vt := u.OfWebSearchTool20260318; vt != nil {
		return (*string)(&vt.ResponseInclusion)
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return (*string)(&vt.ResponseInclusion)
	}
	return nil
}

// Returns a pointer to the underlying variant's AllowedCallers property, if
// present.
func (u BetaToolUnionParam) GetAllowedCallers() []string {
	if vt := u.OfTool; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfBashTool20241022; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfBashTool20250124; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfCodeExecutionTool20250522; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfCodeExecutionTool20250825; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfCodeExecutionTool20260120; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfCodeExecutionTool20260521; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfComputerUseTool20241022; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfMemoryTool20250818; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfTextEditor20241022; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfTextEditor20250124; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfTextEditor20250429; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfTextEditor20250728; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebSearchTool20250305; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebFetchTool20250910; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfAdvisorTool20260301; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfToolSearchToolBm25_20251119; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfToolSearchToolRegex20251119; vt != nil {
		return vt.AllowedCallers
	}
	return nil
}

// Returns a pointer to the underlying variant's CacheControl property, if present.
func (u BetaToolUnionParam) GetCacheControl() *BetaCacheControlEphemeralParam {
	if vt := u.OfTool; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfBashTool20241022; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfBashTool20250124; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfCodeExecutionTool20250522; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfCodeExecutionTool20250825; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfCodeExecutionTool20260120; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfCodeExecutionTool20260521; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfBrowserToolset20260801; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfComputerUseTool20241022; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfMemoryTool20250818; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfTextEditor20241022; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfComputerToolset20260801; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfTextEditor20250124; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfTextEditor20250429; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfTextEditor20250728; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebSearchTool20250305; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebFetchTool20250910; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfAdvisorTool20260301; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolSearchToolBm25_20251119; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolSearchToolRegex20251119; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfMCPToolset; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWaitTool20261101; vt != nil {
		return &vt.CacheControl
	}
	return nil
}

// Returns a pointer to the underlying variant's InputExamples property, if
// present.
func (u BetaToolUnionParam) GetInputExamples() []map[string]any {
	if vt := u.OfTool; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfBashTool20241022; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfBashTool20250124; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfComputerUseTool20241022; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfMemoryTool20250818; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfTextEditor20241022; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfTextEditor20250124; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfTextEditor20250429; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfTextEditor20250728; vt != nil {
		return vt.InputExamples
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaToolUnionParam) GetConfigs() (res betaToolUnionParamConfigs) {
	if vt := u.OfBrowserToolset20260801; vt != nil {
		res.any = &vt.Configs
	} else if vt := u.OfComputerToolset20260801; vt != nil {
		res.any = &vt.Configs
	} else if vt := u.OfMCPToolset; vt != nil {
		res.any = &vt.Configs
	}
	return
}

// Can have the runtime types [*BetaBrowserToolsetConfigsParam],
// [*BetaComputerToolsetConfigsParam], [*map[string]BetaMCPToolConfigParam]
type betaToolUnionParamConfigs struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserToolsetConfigsParam:
//	case *anthropic.BetaComputerToolsetConfigsParam:
//	case *map[string]anthropic.BetaMCPToolConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigs) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetCloseTab() *BetaBrowserCloseTabConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.CloseTab
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetFileUpload() *BetaBrowserFileUploadConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.FileUpload
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetFind() *BetaBrowserFindConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.Find
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetFormInput() *BetaBrowserFormInputConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.FormInput
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetGetPageText() *BetaBrowserGetPageTextConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.GetPageText
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetHover() *BetaBrowserHoverConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.Hover
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetJavascriptExec() *BetaBrowserJavascriptExecConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.JavascriptExec
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetListTabs() *BetaBrowserListTabsConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.ListTabs
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetNavigate() *BetaBrowserNavigateConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.Navigate
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetNewTab() *BetaBrowserNewTabConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.NewTab
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetReadConsole() *BetaBrowserReadConsoleConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.ReadConsole
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetReadNetwork() *BetaBrowserReadNetworkConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.ReadNetwork
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetReadPage() *BetaBrowserReadPageConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.ReadPage
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetScrollTo() *BetaBrowserScrollToConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.ScrollTo
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetSwitchTab() *BetaBrowserSwitchTabConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.SwitchTab
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigs) GetCursorPosition() *BetaComputerCursorPositionConfigParam {
	switch vt := u.any.(type) {
	case *BetaComputerToolsetConfigsParam:
		return &vt.CursorPosition
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetDoubleClick() (res betaToolUnionParamConfigsDoubleClick) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.DoubleClick
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.DoubleClick
	}
	return res
}

// Can have the runtime types [*BetaBrowserDoubleClickConfigParam],
// [*BetaComputerDoubleClickConfigParam]
type betaToolUnionParamConfigsDoubleClick struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserDoubleClickConfigParam:
//	case *anthropic.BetaComputerDoubleClickConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsDoubleClick) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsDoubleClick) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserDoubleClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerDoubleClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsDoubleClick) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserDoubleClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerDoubleClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetHoldKey() (res betaToolUnionParamConfigsHoldKey) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.HoldKey
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.HoldKey
	}
	return res
}

// Can have the runtime types [*BetaBrowserHoldKeyConfigParam],
// [*BetaComputerHoldKeyConfigParam]
type betaToolUnionParamConfigsHoldKey struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserHoldKeyConfigParam:
//	case *anthropic.BetaComputerHoldKeyConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsHoldKey) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsHoldKey) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserHoldKeyConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerHoldKeyConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsHoldKey) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserHoldKeyConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerHoldKeyConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetKey() (res betaToolUnionParamConfigsKey) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.Key
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.Key
	}
	return res
}

// Can have the runtime types [*BetaBrowserKeyConfigParam],
// [*BetaComputerKeyConfigParam]
type betaToolUnionParamConfigsKey struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserKeyConfigParam:
//	case *anthropic.BetaComputerKeyConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsKey) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsKey) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserKeyConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerKeyConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsKey) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserKeyConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerKeyConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetLeftClick() (res betaToolUnionParamConfigsLeftClick) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.LeftClick
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.LeftClick
	}
	return res
}

// Can have the runtime types [*BetaBrowserLeftClickConfigParam],
// [*BetaComputerLeftClickConfigParam]
type betaToolUnionParamConfigsLeftClick struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserLeftClickConfigParam:
//	case *anthropic.BetaComputerLeftClickConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsLeftClick) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsLeftClick) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerLeftClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsLeftClick) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerLeftClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetLeftClickDrag() (res betaToolUnionParamConfigsLeftClickDrag) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.LeftClickDrag
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.LeftClickDrag
	}
	return res
}

// Can have the runtime types [*BetaBrowserLeftClickDragConfigParam],
// [*BetaComputerLeftClickDragConfigParam]
type betaToolUnionParamConfigsLeftClickDrag struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserLeftClickDragConfigParam:
//	case *anthropic.BetaComputerLeftClickDragConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsLeftClickDrag) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsLeftClickDrag) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftClickDragConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerLeftClickDragConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsLeftClickDrag) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftClickDragConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerLeftClickDragConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetLeftMouseDown() (res betaToolUnionParamConfigsLeftMouseDown) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.LeftMouseDown
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.LeftMouseDown
	}
	return res
}

// Can have the runtime types [*BetaBrowserLeftMouseDownConfigParam],
// [*BetaComputerLeftMouseDownConfigParam]
type betaToolUnionParamConfigsLeftMouseDown struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserLeftMouseDownConfigParam:
//	case *anthropic.BetaComputerLeftMouseDownConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsLeftMouseDown) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsLeftMouseDown) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftMouseDownConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerLeftMouseDownConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsLeftMouseDown) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftMouseDownConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerLeftMouseDownConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetLeftMouseUp() (res betaToolUnionParamConfigsLeftMouseUp) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.LeftMouseUp
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.LeftMouseUp
	}
	return res
}

// Can have the runtime types [*BetaBrowserLeftMouseUpConfigParam],
// [*BetaComputerLeftMouseUpConfigParam]
type betaToolUnionParamConfigsLeftMouseUp struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserLeftMouseUpConfigParam:
//	case *anthropic.BetaComputerLeftMouseUpConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsLeftMouseUp) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsLeftMouseUp) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftMouseUpConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerLeftMouseUpConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsLeftMouseUp) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftMouseUpConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerLeftMouseUpConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetMiddleClick() (res betaToolUnionParamConfigsMiddleClick) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.MiddleClick
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.MiddleClick
	}
	return res
}

// Can have the runtime types [*BetaBrowserMiddleClickConfigParam],
// [*BetaComputerMiddleClickConfigParam]
type betaToolUnionParamConfigsMiddleClick struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserMiddleClickConfigParam:
//	case *anthropic.BetaComputerMiddleClickConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsMiddleClick) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsMiddleClick) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserMiddleClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerMiddleClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsMiddleClick) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserMiddleClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerMiddleClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetMouseMove() (res betaToolUnionParamConfigsMouseMove) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.MouseMove
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.MouseMove
	}
	return res
}

// Can have the runtime types [*BetaBrowserMouseMoveConfigParam],
// [*BetaComputerMouseMoveConfigParam]
type betaToolUnionParamConfigsMouseMove struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserMouseMoveConfigParam:
//	case *anthropic.BetaComputerMouseMoveConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsMouseMove) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsMouseMove) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserMouseMoveConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerMouseMoveConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsMouseMove) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserMouseMoveConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerMouseMoveConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetRightClick() (res betaToolUnionParamConfigsRightClick) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.RightClick
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.RightClick
	}
	return res
}

// Can have the runtime types [*BetaBrowserRightClickConfigParam],
// [*BetaComputerRightClickConfigParam]
type betaToolUnionParamConfigsRightClick struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserRightClickConfigParam:
//	case *anthropic.BetaComputerRightClickConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsRightClick) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsRightClick) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserRightClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerRightClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsRightClick) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserRightClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerRightClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetScreenshot() (res betaToolUnionParamConfigsScreenshot) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.Screenshot
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.Screenshot
	}
	return res
}

// Can have the runtime types [*BetaBrowserScreenshotConfigParam],
// [*BetaComputerScreenshotConfigParam]
type betaToolUnionParamConfigsScreenshot struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserScreenshotConfigParam:
//	case *anthropic.BetaComputerScreenshotConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsScreenshot) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsScreenshot) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserScreenshotConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerScreenshotConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsScreenshot) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserScreenshotConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerScreenshotConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetScroll() (res betaToolUnionParamConfigsScroll) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.Scroll
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.Scroll
	}
	return res
}

// Can have the runtime types [*BetaBrowserScrollConfigParam],
// [*BetaComputerScrollConfigParam]
type betaToolUnionParamConfigsScroll struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserScrollConfigParam:
//	case *anthropic.BetaComputerScrollConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsScroll) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsScroll) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserScrollConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerScrollConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsScroll) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserScrollConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerScrollConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetTripleClick() (res betaToolUnionParamConfigsTripleClick) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.TripleClick
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.TripleClick
	}
	return res
}

// Can have the runtime types [*BetaBrowserTripleClickConfigParam],
// [*BetaComputerTripleClickConfigParam]
type betaToolUnionParamConfigsTripleClick struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserTripleClickConfigParam:
//	case *anthropic.BetaComputerTripleClickConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsTripleClick) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsTripleClick) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserTripleClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerTripleClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsTripleClick) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserTripleClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerTripleClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetType() (res betaToolUnionParamConfigsType) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.Type
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.Type
	}
	return res
}

// Can have the runtime types [*BetaBrowserTypeConfigParam],
// [*BetaComputerTypeConfigParam]
type betaToolUnionParamConfigsType struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserTypeConfigParam:
//	case *anthropic.BetaComputerTypeConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsType) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsType) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserTypeConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerTypeConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsType) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserTypeConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerTypeConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetWait() (res betaToolUnionParamConfigsWait) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.Wait
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.Wait
	}
	return res
}

// Can have the runtime types [*BetaBrowserWaitConfigParam],
// [*BetaComputerWaitConfigParam]
type betaToolUnionParamConfigsWait struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserWaitConfigParam:
//	case *anthropic.BetaComputerWaitConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsWait) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsWait) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserWaitConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerWaitConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsWait) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserWaitConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerWaitConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaToolUnionParamConfigs) GetZoom() (res betaToolUnionParamConfigsZoom) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.Zoom
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.Zoom
	}
	return res
}

// Can have the runtime types [*BetaBrowserZoomConfigParam],
// [*BetaComputerZoomConfigParam]
type betaToolUnionParamConfigsZoom struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserZoomConfigParam:
//	case *anthropic.BetaComputerZoomConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaToolUnionParamConfigsZoom) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsZoom) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserZoomConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerZoomConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaToolUnionParamConfigsZoom) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserZoomConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerZoomConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a pointer to the underlying variant's AllowedDomains property, if
// present.
func (u BetaToolUnionParam) GetAllowedDomains() []string {
	if vt := u.OfWebSearchTool20250305; vt != nil {
		return vt.AllowedDomains
	} else if vt := u.OfWebFetchTool20250910; vt != nil {
		return vt.AllowedDomains
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return vt.AllowedDomains
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return vt.AllowedDomains
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return vt.AllowedDomains
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return vt.AllowedDomains
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return vt.AllowedDomains
	}
	return nil
}

// Returns a pointer to the underlying variant's BlockedDomains property, if
// present.
func (u BetaToolUnionParam) GetBlockedDomains() []string {
	if vt := u.OfWebSearchTool20250305; vt != nil {
		return vt.BlockedDomains
	} else if vt := u.OfWebFetchTool20250910; vt != nil {
		return vt.BlockedDomains
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return vt.BlockedDomains
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return vt.BlockedDomains
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return vt.BlockedDomains
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return vt.BlockedDomains
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return vt.BlockedDomains
	}
	return nil
}

// Returns a pointer to the underlying variant's UserLocation property, if present.
func (u BetaToolUnionParam) GetUserLocation() *BetaUserLocationParam {
	if vt := u.OfWebSearchTool20250305; vt != nil {
		return &vt.UserLocation
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return &vt.UserLocation
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return &vt.UserLocation
	}
	return nil
}

// Returns a pointer to the underlying variant's Citations property, if present.
func (u BetaToolUnionParam) GetCitations() *BetaCitationsConfigParam {
	if vt := u.OfWebFetchTool20250910; vt != nil {
		return &vt.Citations
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return &vt.Citations
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return &vt.Citations
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return &vt.Citations
	}
	return nil
}

// Returns a pointer to the underlying variant's URLSources property, if present.
func (u BetaToolUnionParam) GetURLSources() *BetaWebFetchURLSourcesParam {
	if vt := u.OfWebFetchTool20250910; vt != nil {
		return &vt.URLSources
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return &vt.URLSources
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return &vt.URLSources
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return &vt.URLSources
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaToolUseBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaToolUseBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaToolUseBlockCaller is implemented by each variant of
// [BetaToolUseBlockCallerUnion] to add type safety for the return type of
// [BetaToolUseBlockCallerUnion.AsAny]
type anyBetaToolUseBlockCaller interface {
	implBetaToolUseBlockCallerUnion()
}

func (BetaDirectCaller) implBetaToolUseBlockCallerUnion()             {}
func (BetaServerToolCaller) implBetaToolUseBlockCallerUnion()         {}
func (BetaServerToolCaller20260120) implBetaToolUseBlockCallerUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaToolUseBlockCallerUnion.AsAny().(type) {
//	case anthropic.BetaDirectCaller:
//	case anthropic.BetaServerToolCaller:
//	case anthropic.BetaServerToolCaller20260120:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaToolUseBlockCallerUnion) AsAny() anyBetaToolUseBlockCaller {
	switch u.Type {
	case "direct":
		return u.AsDirect()
	case "code_execution_20250825":
		return u.AsCodeExecution20250825()
	case "code_execution_20260120":
		return u.AsCodeExecution20260120()
	}
	return nil
}

func (u BetaToolUseBlockCallerUnion) AsDirect() (v BetaDirectCaller) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaToolUseBlockCallerUnion) AsCodeExecution20250825() (v BetaServerToolCaller) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaToolUseBlockCallerUnion) AsCodeExecution20260120() (v BetaServerToolCaller20260120) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaToolUseBlockCallerUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaToolUseBlockCallerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolUseBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolUseBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaToolUseBlockParamCallerUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfDirect, u.OfCodeExecution20250825, u.OfCodeExecution20260120)
}
func (u *BetaToolUseBlockParamCallerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaToolUseBlockParamCallerUnion) asAny() any {
	if !param.IsOmitted(u.OfDirect) {
		return u.OfDirect
	} else if !param.IsOmitted(u.OfCodeExecution20250825) {
		return u.OfCodeExecution20250825
	} else if !param.IsOmitted(u.OfCodeExecution20260120) {
		return u.OfCodeExecution20260120
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUseBlockParamCallerUnion) GetType() *string {
	if vt := u.OfDirect; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecution20250825; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecution20260120; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaToolUseBlockParamCallerUnion) GetToolID() *string {
	if vt := u.OfCodeExecution20250825; vt != nil {
		return (*string)(&vt.ToolID)
	} else if vt := u.OfCodeExecution20260120; vt != nil {
		return (*string)(&vt.ToolID)
	}
	return nil
}

// anyBetaToolUseCaller is implemented by each variant of [BetaToolUseCallerUnion]
// to add type safety for the return type of [BetaToolUseCallerUnion.AsAny]
type anyBetaToolUseCaller interface {
	implBetaToolUseCallerUnion()
}

func (BetaDirectCaller) implBetaToolUseCallerUnion()             {}
func (BetaServerToolCaller) implBetaToolUseCallerUnion()         {}
func (BetaServerToolCaller20260120) implBetaToolUseCallerUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaToolUseCallerUnion.AsAny().(type) {
//	case anthropic.BetaDirectCaller:
//	case anthropic.BetaServerToolCaller:
//	case anthropic.BetaServerToolCaller20260120:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaToolUseCallerUnion) AsAny() anyBetaToolUseCaller {
	switch u.Type {
	case "direct":
		return u.AsDirect()
	case "code_execution_20250825":
		return u.AsCodeExecution20250825()
	case "code_execution_20260120":
		return u.AsCodeExecution20260120()
	}
	return nil
}

func (u BetaToolUseCallerUnion) AsDirect() (v BetaDirectCaller) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaToolUseCallerUnion) AsCodeExecution20250825() (v BetaServerToolCaller) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaToolUseCallerUnion) AsCodeExecution20260120() (v BetaServerToolCaller20260120) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaToolUseCallerUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaToolUseCallerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaToolUseStopDetails) RawJSON() string { return r.JSON.raw }
func (r *BetaToolUseStopDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolUsesKeepParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolUsesKeepParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaToolUsesTriggerParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaToolUsesTriggerParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaToolsetToolUseBlockUnion) AsResponseBrowserToolUseBlock() (v BetaBrowserToolUseBlockUnion) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaToolsetToolUseBlockUnion) AsResponseComputerToolUseBlock() (v BetaComputerToolUseBlockUnion) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaToolsetToolUseBlockUnion) AsResponseToolUseBlock() (v BetaToolUseBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaToolsetToolUseBlockUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaToolsetToolUseBlockUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaToolsetToolUseBlockUnionInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaToolsetToolUseBlockUnionInputTarget) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaToolsetToolUseBlockUnionInputDuration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r *BetaToolsetToolUseBlockUnionCaller) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaURLImageSourceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaURLImageSourceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaURLPDFSourceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaURLPDFSourceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaUsage) RawJSON() string { return r.JSON.raw }
func (r *BetaUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaUserLocation) RawJSON() string { return r.JSON.raw }
func (r *BetaUserLocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaUserLocation to a BetaUserLocationParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaUserLocationParam.Overrides()
func (r BetaUserLocation) ToParam() BetaUserLocationParam {
	return param.Override[BetaUserLocationParam](json.RawMessage(r.RawJSON()))
}

func (r BetaUserLocationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaUserLocationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaUserMessageParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaUserMessageParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWaitTool20261101) RawJSON() string { return r.JSON.raw }
func (r *BetaWaitTool20261101) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWaitTool20261101 to a BetaWaitTool20261101Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWaitTool20261101Param.Overrides()
func (r BetaWaitTool20261101) ToParam() BetaWaitTool20261101Param {
	return param.Override[BetaWaitTool20261101Param](json.RawMessage(r.RawJSON()))
}

func (r BetaWaitTool20261101Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWaitTool20261101Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaWebFetchBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchTool20250910) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchTool20250910) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebFetchTool20250910 to a
// BetaWebFetchTool20250910Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebFetchTool20250910Param.Overrides()
func (r BetaWebFetchTool20250910) ToParam() BetaWebFetchTool20250910Param {
	return param.Override[BetaWebFetchTool20250910Param](json.RawMessage(r.RawJSON()))
}

func (r BetaWebFetchTool20250910Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchTool20250910Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchTool20260209) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchTool20260209) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebFetchTool20260209 to a
// BetaWebFetchTool20260209Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebFetchTool20260209Param.Overrides()
func (r BetaWebFetchTool20260209) ToParam() BetaWebFetchTool20260209Param {
	return param.Override[BetaWebFetchTool20260209Param](json.RawMessage(r.RawJSON()))
}

func (r BetaWebFetchTool20260209Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchTool20260209Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchTool20260309) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchTool20260309) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebFetchTool20260309 to a
// BetaWebFetchTool20260309Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebFetchTool20260309Param.Overrides()
func (r BetaWebFetchTool20260309) ToParam() BetaWebFetchTool20260309Param {
	return param.Override[BetaWebFetchTool20260309Param](json.RawMessage(r.RawJSON()))
}

func (r BetaWebFetchTool20260309Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchTool20260309Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchTool20260318) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchTool20260318) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebFetchTool20260318 to a
// BetaWebFetchTool20260318Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebFetchTool20260318Param.Overrides()
func (r BetaWebFetchTool20260318) ToParam() BetaWebFetchTool20260318Param {
	return param.Override[BetaWebFetchTool20260318Param](json.RawMessage(r.RawJSON()))
}

func (r BetaWebFetchTool20260318Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchTool20260318Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchToolResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchToolResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaWebFetchToolResultBlockContentUnion) AsResponseWebFetchToolResultError() (v BetaWebFetchToolResultErrorBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebFetchToolResultBlockContentUnion) AsResponseWebFetchResultBlock() (v BetaWebFetchBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaWebFetchToolResultBlockContentUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaWebFetchToolResultBlockContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaWebFetchToolResultBlockCaller is implemented by each variant of
// [BetaWebFetchToolResultBlockCallerUnion] to add type safety for the return type
// of [BetaWebFetchToolResultBlockCallerUnion.AsAny]
type anyBetaWebFetchToolResultBlockCaller interface {
	implBetaWebFetchToolResultBlockCallerUnion()
}

func (BetaDirectCaller) implBetaWebFetchToolResultBlockCallerUnion()             {}
func (BetaServerToolCaller) implBetaWebFetchToolResultBlockCallerUnion()         {}
func (BetaServerToolCaller20260120) implBetaWebFetchToolResultBlockCallerUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaWebFetchToolResultBlockCallerUnion.AsAny().(type) {
//	case anthropic.BetaDirectCaller:
//	case anthropic.BetaServerToolCaller:
//	case anthropic.BetaServerToolCaller20260120:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaWebFetchToolResultBlockCallerUnion) AsAny() anyBetaWebFetchToolResultBlockCaller {
	switch u.Type {
	case "direct":
		return u.AsDirect()
	case "code_execution_20250825":
		return u.AsCodeExecution20250825()
	case "code_execution_20260120":
		return u.AsCodeExecution20260120()
	}
	return nil
}

func (u BetaWebFetchToolResultBlockCallerUnion) AsDirect() (v BetaDirectCaller) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebFetchToolResultBlockCallerUnion) AsCodeExecution20250825() (v BetaServerToolCaller) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebFetchToolResultBlockCallerUnion) AsCodeExecution20260120() (v BetaServerToolCaller20260120) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaWebFetchToolResultBlockCallerUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaWebFetchToolResultBlockCallerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaWebFetchToolResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchToolResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaWebFetchToolResultBlockParamContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfRequestWebFetchToolResultError, u.OfRequestWebFetchResultBlock)
}
func (u *BetaWebFetchToolResultBlockParamContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaWebFetchToolResultBlockParamContentUnion) asAny() any {
	if !param.IsOmitted(u.OfRequestWebFetchToolResultError) {
		return u.OfRequestWebFetchToolResultError
	} else if !param.IsOmitted(u.OfRequestWebFetchResultBlock) {
		return u.OfRequestWebFetchResultBlock
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaWebFetchToolResultBlockParamContentUnion) GetErrorCode() *string {
	if vt := u.OfRequestWebFetchToolResultError; vt != nil {
		return (*string)(&vt.ErrorCode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaWebFetchToolResultBlockParamContentUnion) GetContent() *BetaRequestDocumentBlockParam {
	if vt := u.OfRequestWebFetchResultBlock; vt != nil {
		return &vt.Content
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaWebFetchToolResultBlockParamContentUnion) GetURL() *string {
	if vt := u.OfRequestWebFetchResultBlock; vt != nil {
		return &vt.URL
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaWebFetchToolResultBlockParamContentUnion) GetRetrievedAt() *string {
	if vt := u.OfRequestWebFetchResultBlock; vt != nil && vt.RetrievedAt.Valid() {
		return &vt.RetrievedAt.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaWebFetchToolResultBlockParamContentUnion) GetType() *string {
	if vt := u.OfRequestWebFetchToolResultError; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfRequestWebFetchResultBlock; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

func (u BetaWebFetchToolResultBlockParamCallerUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfDirect, u.OfCodeExecution20250825, u.OfCodeExecution20260120)
}
func (u *BetaWebFetchToolResultBlockParamCallerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaWebFetchToolResultBlockParamCallerUnion) asAny() any {
	if !param.IsOmitted(u.OfDirect) {
		return u.OfDirect
	} else if !param.IsOmitted(u.OfCodeExecution20250825) {
		return u.OfCodeExecution20250825
	} else if !param.IsOmitted(u.OfCodeExecution20260120) {
		return u.OfCodeExecution20260120
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaWebFetchToolResultBlockParamCallerUnion) GetType() *string {
	if vt := u.OfDirect; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecution20250825; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecution20260120; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaWebFetchToolResultBlockParamCallerUnion) GetToolID() *string {
	if vt := u.OfCodeExecution20250825; vt != nil {
		return (*string)(&vt.ToolID)
	} else if vt := u.OfCodeExecution20260120; vt != nil {
		return (*string)(&vt.ToolID)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchToolResultErrorBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchToolResultErrorBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaWebFetchToolResultErrorBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchToolResultErrorBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchURLSourceAll) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchURLSourceAll) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebFetchURLSourceAll to a
// BetaWebFetchURLSourceAllParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebFetchURLSourceAllParam.Overrides()
func (r BetaWebFetchURLSourceAll) ToParam() BetaWebFetchURLSourceAllParam {
	return param.Override[BetaWebFetchURLSourceAllParam](json.RawMessage(r.RawJSON()))
}

func (r BetaWebFetchURLSourceAllParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchURLSourceAllParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchURLSourceExcept) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchURLSourceExcept) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebFetchURLSourceExcept to a
// BetaWebFetchURLSourceExceptParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebFetchURLSourceExceptParam.Overrides()
func (r BetaWebFetchURLSourceExcept) ToParam() BetaWebFetchURLSourceExceptParam {
	return param.Override[BetaWebFetchURLSourceExceptParam](json.RawMessage(r.RawJSON()))
}

func (r BetaWebFetchURLSourceExceptParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchURLSourceExceptParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchURLSourceNone) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchURLSourceNone) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebFetchURLSourceNone to a
// BetaWebFetchURLSourceNoneParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebFetchURLSourceNoneParam.Overrides()
func (r BetaWebFetchURLSourceNone) ToParam() BetaWebFetchURLSourceNoneParam {
	return param.Override[BetaWebFetchURLSourceNoneParam](json.RawMessage(r.RawJSON()))
}

func (r BetaWebFetchURLSourceNoneParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchURLSourceNoneParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchURLSourceOnly) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchURLSourceOnly) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebFetchURLSourceOnly to a
// BetaWebFetchURLSourceOnlyParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebFetchURLSourceOnlyParam.Overrides()
func (r BetaWebFetchURLSourceOnly) ToParam() BetaWebFetchURLSourceOnlyParam {
	return param.Override[BetaWebFetchURLSourceOnlyParam](json.RawMessage(r.RawJSON()))
}

func (r BetaWebFetchURLSourceOnlyParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchURLSourceOnlyParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchURLSourceToolReference) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchURLSourceToolReference) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebFetchURLSourceToolReference to a
// BetaWebFetchURLSourceToolReferenceParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebFetchURLSourceToolReferenceParam.Overrides()
func (r BetaWebFetchURLSourceToolReference) ToParam() BetaWebFetchURLSourceToolReferenceParam {
	return param.Override[BetaWebFetchURLSourceToolReferenceParam](json.RawMessage(r.RawJSON()))
}

func (r BetaWebFetchURLSourceToolReferenceParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchURLSourceToolReferenceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebFetchURLSources) RawJSON() string { return r.JSON.raw }
func (r *BetaWebFetchURLSources) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebFetchURLSources to a BetaWebFetchURLSourcesParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebFetchURLSourcesParam.Overrides()
func (r BetaWebFetchURLSources) ToParam() BetaWebFetchURLSourcesParam {
	return param.Override[BetaWebFetchURLSourcesParam](json.RawMessage(r.RawJSON()))
}

// anyBetaWebFetchURLSourcesClientToolResults is implemented by each variant of
// [BetaWebFetchURLSourcesClientToolResultsUnion] to add type safety for the return
// type of [BetaWebFetchURLSourcesClientToolResultsUnion.AsAny]
type anyBetaWebFetchURLSourcesClientToolResults interface {
	implBetaWebFetchURLSourcesClientToolResultsUnion()
}

func (BetaWebFetchURLSourceAll) implBetaWebFetchURLSourcesClientToolResultsUnion()    {}
func (BetaWebFetchURLSourceNone) implBetaWebFetchURLSourcesClientToolResultsUnion()   {}
func (BetaWebFetchURLSourceOnly) implBetaWebFetchURLSourcesClientToolResultsUnion()   {}
func (BetaWebFetchURLSourceExcept) implBetaWebFetchURLSourcesClientToolResultsUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaWebFetchURLSourcesClientToolResultsUnion.AsAny().(type) {
//	case anthropic.BetaWebFetchURLSourceAll:
//	case anthropic.BetaWebFetchURLSourceNone:
//	case anthropic.BetaWebFetchURLSourceOnly:
//	case anthropic.BetaWebFetchURLSourceExcept:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaWebFetchURLSourcesClientToolResultsUnion) AsAny() anyBetaWebFetchURLSourcesClientToolResults {
	switch u.Type {
	case "all":
		return u.AsAll()
	case "none":
		return u.AsNone()
	case "only":
		return u.AsOnly()
	case "except":
		return u.AsExcept()
	}
	return nil
}

func (u BetaWebFetchURLSourcesClientToolResultsUnion) AsAll() (v BetaWebFetchURLSourceAll) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebFetchURLSourcesClientToolResultsUnion) AsNone() (v BetaWebFetchURLSourceNone) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebFetchURLSourcesClientToolResultsUnion) AsOnly() (v BetaWebFetchURLSourceOnly) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebFetchURLSourcesClientToolResultsUnion) AsExcept() (v BetaWebFetchURLSourceExcept) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaWebFetchURLSourcesClientToolResultsUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaWebFetchURLSourcesClientToolResultsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaWebFetchURLSourcesServerToolResults is implemented by each variant of
// [BetaWebFetchURLSourcesServerToolResultsUnion] to add type safety for the return
// type of [BetaWebFetchURLSourcesServerToolResultsUnion.AsAny]
type anyBetaWebFetchURLSourcesServerToolResults interface {
	implBetaWebFetchURLSourcesServerToolResultsUnion()
}

func (BetaWebFetchURLSourceAll) implBetaWebFetchURLSourcesServerToolResultsUnion()    {}
func (BetaWebFetchURLSourceNone) implBetaWebFetchURLSourcesServerToolResultsUnion()   {}
func (BetaWebFetchURLSourceOnly) implBetaWebFetchURLSourcesServerToolResultsUnion()   {}
func (BetaWebFetchURLSourceExcept) implBetaWebFetchURLSourcesServerToolResultsUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaWebFetchURLSourcesServerToolResultsUnion.AsAny().(type) {
//	case anthropic.BetaWebFetchURLSourceAll:
//	case anthropic.BetaWebFetchURLSourceNone:
//	case anthropic.BetaWebFetchURLSourceOnly:
//	case anthropic.BetaWebFetchURLSourceExcept:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaWebFetchURLSourcesServerToolResultsUnion) AsAny() anyBetaWebFetchURLSourcesServerToolResults {
	switch u.Type {
	case "all":
		return u.AsAll()
	case "none":
		return u.AsNone()
	case "only":
		return u.AsOnly()
	case "except":
		return u.AsExcept()
	}
	return nil
}

func (u BetaWebFetchURLSourcesServerToolResultsUnion) AsAll() (v BetaWebFetchURLSourceAll) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebFetchURLSourcesServerToolResultsUnion) AsNone() (v BetaWebFetchURLSourceNone) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebFetchURLSourcesServerToolResultsUnion) AsOnly() (v BetaWebFetchURLSourceOnly) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebFetchURLSourcesServerToolResultsUnion) AsExcept() (v BetaWebFetchURLSourceExcept) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaWebFetchURLSourcesServerToolResultsUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaWebFetchURLSourcesServerToolResultsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaWebFetchURLSourcesUserInput is implemented by each variant of
// [BetaWebFetchURLSourcesUserInputUnion] to add type safety for the return type of
// [BetaWebFetchURLSourcesUserInputUnion.AsAny]
type anyBetaWebFetchURLSourcesUserInput interface {
	implBetaWebFetchURLSourcesUserInputUnion()
}

func (BetaWebFetchURLSourceAll) implBetaWebFetchURLSourcesUserInputUnion()  {}
func (BetaWebFetchURLSourceNone) implBetaWebFetchURLSourcesUserInputUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaWebFetchURLSourcesUserInputUnion.AsAny().(type) {
//	case anthropic.BetaWebFetchURLSourceAll:
//	case anthropic.BetaWebFetchURLSourceNone:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaWebFetchURLSourcesUserInputUnion) AsAny() anyBetaWebFetchURLSourcesUserInput {
	switch u.Type {
	case "all":
		return u.AsAll()
	case "none":
		return u.AsNone()
	}
	return nil
}

func (u BetaWebFetchURLSourcesUserInputUnion) AsAll() (v BetaWebFetchURLSourceAll) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebFetchURLSourcesUserInputUnion) AsNone() (v BetaWebFetchURLSourceNone) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaWebFetchURLSourcesUserInputUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaWebFetchURLSourcesUserInputUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaWebFetchURLSourcesParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebFetchURLSourcesParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaWebFetchURLSourcesClientToolResultsUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfAll, u.OfNone, u.OfOnly, u.OfExcept)
}
func (u *BetaWebFetchURLSourcesClientToolResultsUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaWebFetchURLSourcesClientToolResultsUnionParam) asAny() any {
	if !param.IsOmitted(u.OfAll) {
		return u.OfAll
	} else if !param.IsOmitted(u.OfNone) {
		return u.OfNone
	} else if !param.IsOmitted(u.OfOnly) {
		return u.OfOnly
	} else if !param.IsOmitted(u.OfExcept) {
		return u.OfExcept
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaWebFetchURLSourcesClientToolResultsUnionParam) GetType() *string {
	if vt := u.OfAll; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfNone; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfOnly; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfExcept; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's Tools property, if present.
func (u BetaWebFetchURLSourcesClientToolResultsUnionParam) GetTools() []BetaWebFetchURLSourceToolReferenceParam {
	if vt := u.OfOnly; vt != nil {
		return vt.Tools
	} else if vt := u.OfExcept; vt != nil {
		return vt.Tools
	}
	return nil
}

func (u BetaWebFetchURLSourcesServerToolResultsUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfAll, u.OfNone, u.OfOnly, u.OfExcept)
}
func (u *BetaWebFetchURLSourcesServerToolResultsUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaWebFetchURLSourcesServerToolResultsUnionParam) asAny() any {
	if !param.IsOmitted(u.OfAll) {
		return u.OfAll
	} else if !param.IsOmitted(u.OfNone) {
		return u.OfNone
	} else if !param.IsOmitted(u.OfOnly) {
		return u.OfOnly
	} else if !param.IsOmitted(u.OfExcept) {
		return u.OfExcept
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaWebFetchURLSourcesServerToolResultsUnionParam) GetType() *string {
	if vt := u.OfAll; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfNone; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfOnly; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfExcept; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's Tools property, if present.
func (u BetaWebFetchURLSourcesServerToolResultsUnionParam) GetTools() []BetaWebFetchURLSourceToolReferenceParam {
	if vt := u.OfOnly; vt != nil {
		return vt.Tools
	} else if vt := u.OfExcept; vt != nil {
		return vt.Tools
	}
	return nil
}

func (u BetaWebFetchURLSourcesUserInputUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfAll, u.OfNone)
}
func (u *BetaWebFetchURLSourcesUserInputUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaWebFetchURLSourcesUserInputUnionParam) asAny() any {
	if !param.IsOmitted(u.OfAll) {
		return u.OfAll
	} else if !param.IsOmitted(u.OfNone) {
		return u.OfNone
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaWebFetchURLSourcesUserInputUnionParam) GetType() *string {
	if vt := u.OfAll; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfNone; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaWebSearchResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaWebSearchResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaWebSearchResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebSearchResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebSearchTool20250305) RawJSON() string { return r.JSON.raw }
func (r *BetaWebSearchTool20250305) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebSearchTool20250305 to a
// BetaWebSearchTool20250305Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebSearchTool20250305Param.Overrides()
func (r BetaWebSearchTool20250305) ToParam() BetaWebSearchTool20250305Param {
	return param.Override[BetaWebSearchTool20250305Param](json.RawMessage(r.RawJSON()))
}

func (r BetaWebSearchTool20250305Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebSearchTool20250305Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebSearchTool20260209) RawJSON() string { return r.JSON.raw }
func (r *BetaWebSearchTool20260209) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebSearchTool20260209 to a
// BetaWebSearchTool20260209Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebSearchTool20260209Param.Overrides()
func (r BetaWebSearchTool20260209) ToParam() BetaWebSearchTool20260209Param {
	return param.Override[BetaWebSearchTool20260209Param](json.RawMessage(r.RawJSON()))
}

func (r BetaWebSearchTool20260209Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebSearchTool20260209Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebSearchTool20260318) RawJSON() string { return r.JSON.raw }
func (r *BetaWebSearchTool20260318) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this BetaWebSearchTool20260318 to a
// BetaWebSearchTool20260318Param.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// BetaWebSearchTool20260318Param.Overrides()
func (r BetaWebSearchTool20260318) ToParam() BetaWebSearchTool20260318Param {
	return param.Override[BetaWebSearchTool20260318Param](json.RawMessage(r.RawJSON()))
}

func (r BetaWebSearchTool20260318Param) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebSearchTool20260318Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaWebSearchToolRequestErrorObjectParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebSearchToolRequestErrorObjectParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Returns the unmodified JSON received from the API
func (r BetaWebSearchToolResultBlock) RawJSON() string { return r.JSON.raw }
func (r *BetaWebSearchToolResultBlock) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// anyBetaWebSearchToolResultBlockCaller is implemented by each variant of
// [BetaWebSearchToolResultBlockCallerUnion] to add type safety for the return type
// of [BetaWebSearchToolResultBlockCallerUnion.AsAny]
type anyBetaWebSearchToolResultBlockCaller interface {
	implBetaWebSearchToolResultBlockCallerUnion()
}

func (BetaDirectCaller) implBetaWebSearchToolResultBlockCallerUnion()             {}
func (BetaServerToolCaller) implBetaWebSearchToolResultBlockCallerUnion()         {}
func (BetaServerToolCaller20260120) implBetaWebSearchToolResultBlockCallerUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BetaWebSearchToolResultBlockCallerUnion.AsAny().(type) {
//	case anthropic.BetaDirectCaller:
//	case anthropic.BetaServerToolCaller:
//	case anthropic.BetaServerToolCaller20260120:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BetaWebSearchToolResultBlockCallerUnion) AsAny() anyBetaWebSearchToolResultBlockCaller {
	switch u.Type {
	case "direct":
		return u.AsDirect()
	case "code_execution_20250825":
		return u.AsCodeExecution20250825()
	case "code_execution_20260120":
		return u.AsCodeExecution20260120()
	}
	return nil
}

func (u BetaWebSearchToolResultBlockCallerUnion) AsDirect() (v BetaDirectCaller) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebSearchToolResultBlockCallerUnion) AsCodeExecution20250825() (v BetaServerToolCaller) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebSearchToolResultBlockCallerUnion) AsCodeExecution20260120() (v BetaServerToolCaller20260120) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaWebSearchToolResultBlockCallerUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaWebSearchToolResultBlockCallerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaWebSearchToolResultBlockContentUnion) AsResponseWebSearchToolResultError() (v BetaWebSearchToolResultErrorObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BetaWebSearchToolResultBlockContentUnion) AsBetaWebSearchResultBlockArray() (v []BetaWebSearchResultBlock) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BetaWebSearchToolResultBlockContentUnion) RawJSON() string { return u.JSON.raw }

func (r *BetaWebSearchToolResultBlockContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaWebSearchToolResultBlockParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaWebSearchToolResultBlockParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaWebSearchToolResultBlockParamCallerUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfDirect, u.OfCodeExecution20250825, u.OfCodeExecution20260120)
}
func (u *BetaWebSearchToolResultBlockParamCallerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaWebSearchToolResultBlockParamCallerUnion) asAny() any {
	if !param.IsOmitted(u.OfDirect) {
		return u.OfDirect
	} else if !param.IsOmitted(u.OfCodeExecution20250825) {
		return u.OfCodeExecution20250825
	} else if !param.IsOmitted(u.OfCodeExecution20260120) {
		return u.OfCodeExecution20260120
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaWebSearchToolResultBlockParamCallerUnion) GetType() *string {
	if vt := u.OfDirect; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecution20250825; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecution20260120; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaWebSearchToolResultBlockParamCallerUnion) GetToolID() *string {
	if vt := u.OfCodeExecution20250825; vt != nil {
		return (*string)(&vt.ToolID)
	} else if vt := u.OfCodeExecution20260120; vt != nil {
		return (*string)(&vt.ToolID)
	}
	return nil
}

func (u BetaWebSearchToolResultBlockParamContentUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfResultBlock, u.OfError)
}
func (u *BetaWebSearchToolResultBlockParamContentUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaWebSearchToolResultBlockParamContentUnion) asAny() any {
	if !param.IsOmitted(u.OfResultBlock) {
		return &u.OfResultBlock
	} else if !param.IsOmitted(u.OfError) {
		return u.OfError
	}
	return nil
}

// Returns the unmodified JSON received from the API
func (r BetaWebSearchToolResultErrorObject) RawJSON() string { return r.JSON.raw }
func (r *BetaWebSearchToolResultErrorObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (r BetaMessageNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaMessageNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaMessageNewParamsContainerUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfContainer, u.OfString)
}
func (u *BetaMessageNewParamsContainerUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaMessageNewParamsContainerUnion) asAny() any {
	if !param.IsOmitted(u.OfContainer) {
		return u.OfContainer
	} else if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	}
	return nil
}

func (u BetaMessageNewParamsFallbackCreditTokenUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfString, u.OfFallbackCreditToken)
}
func (u *BetaMessageNewParamsFallbackCreditTokenUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaMessageNewParamsFallbackCreditTokenUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfFallbackCreditToken) {
		return u.OfFallbackCreditToken
	}
	return nil
}

func (r BetaMessageCountTokensParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalParam(r.paramObj, &r)
}
func (r *BetaMessageCountTokensParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func (u BetaMessageCountTokensParamsSystemUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfString, u.OfBetaTextBlockArray)
}
func (u *BetaMessageCountTokensParamsSystemUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaMessageCountTokensParamsSystemUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfBetaTextBlockArray) {
		return &u.OfBetaTextBlockArray
	}
	return nil
}

func (u BetaMessageCountTokensParamsToolUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion[param.ParamStruct](u, u.OfTool,
		u.OfBashTool20241022,
		u.OfBashTool20250124,
		u.OfCodeExecutionTool20250522,
		u.OfCodeExecutionTool20250825,
		u.OfCodeExecutionTool20260120,
		u.OfCodeExecutionTool20260521,
		u.OfBrowserToolset20260801,
		u.OfComputerUseTool20241022,
		u.OfMemoryTool20250818,
		u.OfComputerUseTool20250124,
		u.OfTextEditor20241022,
		u.OfComputerUseTool20251124,
		u.OfComputerToolset20260801,
		u.OfTextEditor20250124,
		u.OfTextEditor20250429,
		u.OfTextEditor20250728,
		u.OfWebSearchTool20250305,
		u.OfWebFetchTool20250910,
		u.OfWebSearchTool20260209,
		u.OfWebFetchTool20260209,
		u.OfWebFetchTool20260309,
		u.OfWebSearchTool20260318,
		u.OfWebFetchTool20260318,
		u.OfAdvisorTool20260301,
		u.OfToolSearchToolBm25_20251119,
		u.OfToolSearchToolRegex20251119,
		u.OfMCPToolset,
		u.OfWaitTool20261101)
}
func (u *BetaMessageCountTokensParamsToolUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BetaMessageCountTokensParamsToolUnion) asAny() any {
	if !param.IsOmitted(u.OfTool) {
		return u.OfTool
	} else if !param.IsOmitted(u.OfBashTool20241022) {
		return u.OfBashTool20241022
	} else if !param.IsOmitted(u.OfBashTool20250124) {
		return u.OfBashTool20250124
	} else if !param.IsOmitted(u.OfCodeExecutionTool20250522) {
		return u.OfCodeExecutionTool20250522
	} else if !param.IsOmitted(u.OfCodeExecutionTool20250825) {
		return u.OfCodeExecutionTool20250825
	} else if !param.IsOmitted(u.OfCodeExecutionTool20260120) {
		return u.OfCodeExecutionTool20260120
	} else if !param.IsOmitted(u.OfCodeExecutionTool20260521) {
		return u.OfCodeExecutionTool20260521
	} else if !param.IsOmitted(u.OfBrowserToolset20260801) {
		return u.OfBrowserToolset20260801
	} else if !param.IsOmitted(u.OfComputerUseTool20241022) {
		return u.OfComputerUseTool20241022
	} else if !param.IsOmitted(u.OfMemoryTool20250818) {
		return u.OfMemoryTool20250818
	} else if !param.IsOmitted(u.OfComputerUseTool20250124) {
		return u.OfComputerUseTool20250124
	} else if !param.IsOmitted(u.OfTextEditor20241022) {
		return u.OfTextEditor20241022
	} else if !param.IsOmitted(u.OfComputerUseTool20251124) {
		return u.OfComputerUseTool20251124
	} else if !param.IsOmitted(u.OfComputerToolset20260801) {
		return u.OfComputerToolset20260801
	} else if !param.IsOmitted(u.OfTextEditor20250124) {
		return u.OfTextEditor20250124
	} else if !param.IsOmitted(u.OfTextEditor20250429) {
		return u.OfTextEditor20250429
	} else if !param.IsOmitted(u.OfTextEditor20250728) {
		return u.OfTextEditor20250728
	} else if !param.IsOmitted(u.OfWebSearchTool20250305) {
		return u.OfWebSearchTool20250305
	} else if !param.IsOmitted(u.OfWebFetchTool20250910) {
		return u.OfWebFetchTool20250910
	} else if !param.IsOmitted(u.OfWebSearchTool20260209) {
		return u.OfWebSearchTool20260209
	} else if !param.IsOmitted(u.OfWebFetchTool20260209) {
		return u.OfWebFetchTool20260209
	} else if !param.IsOmitted(u.OfWebFetchTool20260309) {
		return u.OfWebFetchTool20260309
	} else if !param.IsOmitted(u.OfWebSearchTool20260318) {
		return u.OfWebSearchTool20260318
	} else if !param.IsOmitted(u.OfWebFetchTool20260318) {
		return u.OfWebFetchTool20260318
	} else if !param.IsOmitted(u.OfAdvisorTool20260301) {
		return u.OfAdvisorTool20260301
	} else if !param.IsOmitted(u.OfToolSearchToolBm25_20251119) {
		return u.OfToolSearchToolBm25_20251119
	} else if !param.IsOmitted(u.OfToolSearchToolRegex20251119) {
		return u.OfToolSearchToolRegex20251119
	} else if !param.IsOmitted(u.OfMCPToolset) {
		return u.OfMCPToolset
	} else if !param.IsOmitted(u.OfWaitTool20261101) {
		return u.OfWaitTool20261101
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetInputSchema() *BetaToolInputSchemaParam {
	if vt := u.OfTool; vt != nil {
		return &vt.InputSchema
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetDescription() *string {
	if vt := u.OfTool; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetEagerInputStreaming() *bool {
	if vt := u.OfTool; vt != nil && vt.EagerInputStreaming.Valid() {
		return &vt.EagerInputStreaming.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetEnableZoom() *bool {
	if vt := u.OfComputerUseTool20251124; vt != nil && vt.EnableZoom.Valid() {
		return &vt.EnableZoom.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetMaxCharacters() *int64 {
	if vt := u.OfTextEditor20250728; vt != nil && vt.MaxCharacters.Valid() {
		return &vt.MaxCharacters.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetModel() *Model {
	if vt := u.OfAdvisorTool20260301; vt != nil {
		return &vt.Model
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetCaching() *BetaCacheControlEphemeralParam {
	if vt := u.OfAdvisorTool20260301; vt != nil {
		return &vt.Caching
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetMaxTokens() *int64 {
	if vt := u.OfAdvisorTool20260301; vt != nil && vt.MaxTokens.Valid() {
		return &vt.MaxTokens.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetMCPServerName() *string {
	if vt := u.OfMCPToolset; vt != nil {
		return &vt.MCPServerName
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetDefaultConfig() *BetaMCPToolDefaultConfigParam {
	if vt := u.OfMCPToolset; vt != nil {
		return &vt.DefaultConfig
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetTools() []BetaMCPToolParam {
	if vt := u.OfMCPToolset; vt != nil {
		return vt.Tools
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetMaxWaitSeconds() *int64 {
	if vt := u.OfWaitTool20261101; vt != nil && vt.MaxWaitSeconds.Valid() {
		return &vt.MaxWaitSeconds.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetName() *string {
	if vt := u.OfTool; vt != nil {
		return (*string)(&vt.Name)
	} else if vt := u.OfBashTool20241022; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfBashTool20250124; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfCodeExecutionTool20250522; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfCodeExecutionTool20250825; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfCodeExecutionTool20260120; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfCodeExecutionTool20260521; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfComputerUseTool20241022; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfMemoryTool20250818; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfTextEditor20241022; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfTextEditor20250124; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfTextEditor20250429; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfTextEditor20250728; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebSearchTool20250305; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebFetchTool20250910; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfAdvisorTool20260301; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfToolSearchToolBm25_20251119; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfToolSearchToolRegex20251119; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	} else if vt := u.OfWaitTool20261101; vt != nil {
		return paramutil.AddrOrDefault(vt.Name)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetDeferLoading() *bool {
	if vt := u.OfTool; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfBashTool20241022; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfBashTool20250124; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfCodeExecutionTool20250522; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfCodeExecutionTool20250825; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfCodeExecutionTool20260120; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfCodeExecutionTool20260521; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfComputerUseTool20241022; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfMemoryTool20250818; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfComputerUseTool20250124; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfTextEditor20241022; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfComputerUseTool20251124; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfTextEditor20250124; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfTextEditor20250429; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfTextEditor20250728; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebSearchTool20250305; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebFetchTool20250910; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebSearchTool20260209; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebFetchTool20260209; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebFetchTool20260309; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebSearchTool20260318; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfWebFetchTool20260318; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfAdvisorTool20260301; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfToolSearchToolBm25_20251119; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	} else if vt := u.OfToolSearchToolRegex20251119; vt != nil && vt.DeferLoading.Valid() {
		return &vt.DeferLoading.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetStrict() *bool {
	if vt := u.OfTool; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfBashTool20241022; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfBashTool20250124; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfCodeExecutionTool20250522; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfCodeExecutionTool20250825; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfCodeExecutionTool20260120; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfCodeExecutionTool20260521; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfComputerUseTool20241022; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfMemoryTool20250818; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfComputerUseTool20250124; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfTextEditor20241022; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfComputerUseTool20251124; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfTextEditor20250124; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfTextEditor20250429; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfTextEditor20250728; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebSearchTool20250305; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebFetchTool20250910; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebSearchTool20260209; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebFetchTool20260209; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebFetchTool20260309; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebSearchTool20260318; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfWebFetchTool20260318; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfAdvisorTool20260301; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfToolSearchToolBm25_20251119; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	} else if vt := u.OfToolSearchToolRegex20251119; vt != nil && vt.Strict.Valid() {
		return &vt.Strict.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetType() *string {
	if vt := u.OfTool; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfBashTool20241022; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfBashTool20250124; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecutionTool20250522; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecutionTool20250825; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecutionTool20260120; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfCodeExecutionTool20260521; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfBrowserToolset20260801; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfComputerUseTool20241022; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfMemoryTool20250818; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfTextEditor20241022; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfComputerToolset20260801; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfTextEditor20250124; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfTextEditor20250429; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfTextEditor20250728; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebSearchTool20250305; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebFetchTool20250910; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfAdvisorTool20260301; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfToolSearchToolBm25_20251119; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfToolSearchToolRegex20251119; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfMCPToolset; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	} else if vt := u.OfWaitTool20261101; vt != nil {
		return paramutil.AddrOrDefault(vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetDisplayHeightPx() *int64 {
	if vt := u.OfComputerUseTool20241022; vt != nil {
		return (*int64)(&vt.DisplayHeightPx)
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return (*int64)(&vt.DisplayHeightPx)
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return (*int64)(&vt.DisplayHeightPx)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetDisplayWidthPx() *int64 {
	if vt := u.OfComputerUseTool20241022; vt != nil {
		return (*int64)(&vt.DisplayWidthPx)
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return (*int64)(&vt.DisplayWidthPx)
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return (*int64)(&vt.DisplayWidthPx)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetDisplayNumber() *int64 {
	if vt := u.OfComputerUseTool20241022; vt != nil && vt.DisplayNumber.Valid() {
		return &vt.DisplayNumber.Value
	} else if vt := u.OfComputerUseTool20250124; vt != nil && vt.DisplayNumber.Valid() {
		return &vt.DisplayNumber.Value
	} else if vt := u.OfComputerUseTool20251124; vt != nil && vt.DisplayNumber.Valid() {
		return &vt.DisplayNumber.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetMaxUses() *int64 {
	if vt := u.OfWebSearchTool20250305; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfWebFetchTool20250910; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfWebSearchTool20260209; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfWebFetchTool20260209; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfWebFetchTool20260309; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfWebSearchTool20260318; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfWebFetchTool20260318; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	} else if vt := u.OfAdvisorTool20260301; vt != nil && vt.MaxUses.Valid() {
		return &vt.MaxUses.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetMaxContentTokens() *int64 {
	if vt := u.OfWebFetchTool20250910; vt != nil && vt.MaxContentTokens.Valid() {
		return &vt.MaxContentTokens.Value
	} else if vt := u.OfWebFetchTool20260209; vt != nil && vt.MaxContentTokens.Valid() {
		return &vt.MaxContentTokens.Value
	} else if vt := u.OfWebFetchTool20260309; vt != nil && vt.MaxContentTokens.Valid() {
		return &vt.MaxContentTokens.Value
	} else if vt := u.OfWebFetchTool20260318; vt != nil && vt.MaxContentTokens.Valid() {
		return &vt.MaxContentTokens.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetUseCache() *bool {
	if vt := u.OfWebFetchTool20260309; vt != nil && vt.UseCache.Valid() {
		return &vt.UseCache.Value
	} else if vt := u.OfWebFetchTool20260318; vt != nil && vt.UseCache.Valid() {
		return &vt.UseCache.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetResponseInclusion() *string {
	if vt := u.OfWebSearchTool20260318; vt != nil {
		return (*string)(&vt.ResponseInclusion)
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return (*string)(&vt.ResponseInclusion)
	}
	return nil
}

// Returns a pointer to the underlying variant's AllowedCallers property, if
// present.
func (u BetaMessageCountTokensParamsToolUnion) GetAllowedCallers() []string {
	if vt := u.OfTool; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfBashTool20241022; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfBashTool20250124; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfCodeExecutionTool20250522; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfCodeExecutionTool20250825; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfCodeExecutionTool20260120; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfCodeExecutionTool20260521; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfComputerUseTool20241022; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfMemoryTool20250818; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfTextEditor20241022; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfTextEditor20250124; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfTextEditor20250429; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfTextEditor20250728; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebSearchTool20250305; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebFetchTool20250910; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfAdvisorTool20260301; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfToolSearchToolBm25_20251119; vt != nil {
		return vt.AllowedCallers
	} else if vt := u.OfToolSearchToolRegex20251119; vt != nil {
		return vt.AllowedCallers
	}
	return nil
}

// Returns a pointer to the underlying variant's CacheControl property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetCacheControl() *BetaCacheControlEphemeralParam {
	if vt := u.OfTool; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfBashTool20241022; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfBashTool20250124; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfCodeExecutionTool20250522; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfCodeExecutionTool20250825; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfCodeExecutionTool20260120; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfCodeExecutionTool20260521; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfBrowserToolset20260801; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfComputerUseTool20241022; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfMemoryTool20250818; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfTextEditor20241022; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfComputerToolset20260801; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfTextEditor20250124; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfTextEditor20250429; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfTextEditor20250728; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebSearchTool20250305; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebFetchTool20250910; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfAdvisorTool20260301; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolSearchToolBm25_20251119; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfToolSearchToolRegex20251119; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfMCPToolset; vt != nil {
		return &vt.CacheControl
	} else if vt := u.OfWaitTool20261101; vt != nil {
		return &vt.CacheControl
	}
	return nil
}

// Returns a pointer to the underlying variant's InputExamples property, if
// present.
func (u BetaMessageCountTokensParamsToolUnion) GetInputExamples() []map[string]any {
	if vt := u.OfTool; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfBashTool20241022; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfBashTool20250124; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfComputerUseTool20241022; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfMemoryTool20250818; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfComputerUseTool20250124; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfTextEditor20241022; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfComputerUseTool20251124; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfTextEditor20250124; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfTextEditor20250429; vt != nil {
		return vt.InputExamples
	} else if vt := u.OfTextEditor20250728; vt != nil {
		return vt.InputExamples
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BetaMessageCountTokensParamsToolUnion) GetConfigs() (res betaMessageCountTokensParamsToolUnionConfigs) {
	if vt := u.OfBrowserToolset20260801; vt != nil {
		res.any = &vt.Configs
	} else if vt := u.OfComputerToolset20260801; vt != nil {
		res.any = &vt.Configs
	} else if vt := u.OfMCPToolset; vt != nil {
		res.any = &vt.Configs
	}
	return
}

// Can have the runtime types [*BetaBrowserToolsetConfigsParam],
// [*BetaComputerToolsetConfigsParam], [*map[string]BetaMCPToolConfigParam]
type betaMessageCountTokensParamsToolUnionConfigs struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserToolsetConfigsParam:
//	case *anthropic.BetaComputerToolsetConfigsParam:
//	case *map[string]anthropic.BetaMCPToolConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigs) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetCloseTab() *BetaBrowserCloseTabConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.CloseTab
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetFileUpload() *BetaBrowserFileUploadConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.FileUpload
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetFind() *BetaBrowserFindConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.Find
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetFormInput() *BetaBrowserFormInputConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.FormInput
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetGetPageText() *BetaBrowserGetPageTextConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.GetPageText
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetHover() *BetaBrowserHoverConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.Hover
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetJavascriptExec() *BetaBrowserJavascriptExecConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.JavascriptExec
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetListTabs() *BetaBrowserListTabsConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.ListTabs
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetNavigate() *BetaBrowserNavigateConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.Navigate
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetNewTab() *BetaBrowserNewTabConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.NewTab
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetReadConsole() *BetaBrowserReadConsoleConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.ReadConsole
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetReadNetwork() *BetaBrowserReadNetworkConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.ReadNetwork
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetReadPage() *BetaBrowserReadPageConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.ReadPage
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetScrollTo() *BetaBrowserScrollToConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.ScrollTo
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetSwitchTab() *BetaBrowserSwitchTabConfigParam {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		return &vt.SwitchTab
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigs) GetCursorPosition() *BetaComputerCursorPositionConfigParam {
	switch vt := u.any.(type) {
	case *BetaComputerToolsetConfigsParam:
		return &vt.CursorPosition
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetDoubleClick() (res betaMessageCountTokensParamsToolUnionConfigsDoubleClick) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.DoubleClick
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.DoubleClick
	}
	return res
}

// Can have the runtime types [*BetaBrowserDoubleClickConfigParam],
// [*BetaComputerDoubleClickConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsDoubleClick struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserDoubleClickConfigParam:
//	case *anthropic.BetaComputerDoubleClickConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsDoubleClick) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsDoubleClick) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserDoubleClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerDoubleClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsDoubleClick) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserDoubleClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerDoubleClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetHoldKey() (res betaMessageCountTokensParamsToolUnionConfigsHoldKey) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.HoldKey
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.HoldKey
	}
	return res
}

// Can have the runtime types [*BetaBrowserHoldKeyConfigParam],
// [*BetaComputerHoldKeyConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsHoldKey struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserHoldKeyConfigParam:
//	case *anthropic.BetaComputerHoldKeyConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsHoldKey) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsHoldKey) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserHoldKeyConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerHoldKeyConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsHoldKey) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserHoldKeyConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerHoldKeyConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetKey() (res betaMessageCountTokensParamsToolUnionConfigsKey) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.Key
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.Key
	}
	return res
}

// Can have the runtime types [*BetaBrowserKeyConfigParam],
// [*BetaComputerKeyConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsKey struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserKeyConfigParam:
//	case *anthropic.BetaComputerKeyConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsKey) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsKey) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserKeyConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerKeyConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsKey) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserKeyConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerKeyConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetLeftClick() (res betaMessageCountTokensParamsToolUnionConfigsLeftClick) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.LeftClick
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.LeftClick
	}
	return res
}

// Can have the runtime types [*BetaBrowserLeftClickConfigParam],
// [*BetaComputerLeftClickConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsLeftClick struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserLeftClickConfigParam:
//	case *anthropic.BetaComputerLeftClickConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsLeftClick) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsLeftClick) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerLeftClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsLeftClick) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerLeftClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetLeftClickDrag() (res betaMessageCountTokensParamsToolUnionConfigsLeftClickDrag) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.LeftClickDrag
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.LeftClickDrag
	}
	return res
}

// Can have the runtime types [*BetaBrowserLeftClickDragConfigParam],
// [*BetaComputerLeftClickDragConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsLeftClickDrag struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserLeftClickDragConfigParam:
//	case *anthropic.BetaComputerLeftClickDragConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsLeftClickDrag) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsLeftClickDrag) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftClickDragConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerLeftClickDragConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsLeftClickDrag) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftClickDragConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerLeftClickDragConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetLeftMouseDown() (res betaMessageCountTokensParamsToolUnionConfigsLeftMouseDown) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.LeftMouseDown
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.LeftMouseDown
	}
	return res
}

// Can have the runtime types [*BetaBrowserLeftMouseDownConfigParam],
// [*BetaComputerLeftMouseDownConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsLeftMouseDown struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserLeftMouseDownConfigParam:
//	case *anthropic.BetaComputerLeftMouseDownConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsLeftMouseDown) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsLeftMouseDown) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftMouseDownConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerLeftMouseDownConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsLeftMouseDown) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftMouseDownConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerLeftMouseDownConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetLeftMouseUp() (res betaMessageCountTokensParamsToolUnionConfigsLeftMouseUp) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.LeftMouseUp
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.LeftMouseUp
	}
	return res
}

// Can have the runtime types [*BetaBrowserLeftMouseUpConfigParam],
// [*BetaComputerLeftMouseUpConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsLeftMouseUp struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserLeftMouseUpConfigParam:
//	case *anthropic.BetaComputerLeftMouseUpConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsLeftMouseUp) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsLeftMouseUp) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftMouseUpConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerLeftMouseUpConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsLeftMouseUp) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserLeftMouseUpConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerLeftMouseUpConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetMiddleClick() (res betaMessageCountTokensParamsToolUnionConfigsMiddleClick) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.MiddleClick
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.MiddleClick
	}
	return res
}

// Can have the runtime types [*BetaBrowserMiddleClickConfigParam],
// [*BetaComputerMiddleClickConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsMiddleClick struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserMiddleClickConfigParam:
//	case *anthropic.BetaComputerMiddleClickConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsMiddleClick) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsMiddleClick) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserMiddleClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerMiddleClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsMiddleClick) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserMiddleClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerMiddleClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetMouseMove() (res betaMessageCountTokensParamsToolUnionConfigsMouseMove) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.MouseMove
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.MouseMove
	}
	return res
}

// Can have the runtime types [*BetaBrowserMouseMoveConfigParam],
// [*BetaComputerMouseMoveConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsMouseMove struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserMouseMoveConfigParam:
//	case *anthropic.BetaComputerMouseMoveConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsMouseMove) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsMouseMove) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserMouseMoveConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerMouseMoveConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsMouseMove) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserMouseMoveConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerMouseMoveConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetRightClick() (res betaMessageCountTokensParamsToolUnionConfigsRightClick) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.RightClick
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.RightClick
	}
	return res
}

// Can have the runtime types [*BetaBrowserRightClickConfigParam],
// [*BetaComputerRightClickConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsRightClick struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserRightClickConfigParam:
//	case *anthropic.BetaComputerRightClickConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsRightClick) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsRightClick) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserRightClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerRightClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsRightClick) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserRightClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerRightClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetScreenshot() (res betaMessageCountTokensParamsToolUnionConfigsScreenshot) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.Screenshot
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.Screenshot
	}
	return res
}

// Can have the runtime types [*BetaBrowserScreenshotConfigParam],
// [*BetaComputerScreenshotConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsScreenshot struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserScreenshotConfigParam:
//	case *anthropic.BetaComputerScreenshotConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsScreenshot) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsScreenshot) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserScreenshotConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerScreenshotConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsScreenshot) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserScreenshotConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerScreenshotConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetScroll() (res betaMessageCountTokensParamsToolUnionConfigsScroll) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.Scroll
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.Scroll
	}
	return res
}

// Can have the runtime types [*BetaBrowserScrollConfigParam],
// [*BetaComputerScrollConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsScroll struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserScrollConfigParam:
//	case *anthropic.BetaComputerScrollConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsScroll) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsScroll) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserScrollConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerScrollConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsScroll) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserScrollConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerScrollConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetTripleClick() (res betaMessageCountTokensParamsToolUnionConfigsTripleClick) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.TripleClick
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.TripleClick
	}
	return res
}

// Can have the runtime types [*BetaBrowserTripleClickConfigParam],
// [*BetaComputerTripleClickConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsTripleClick struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserTripleClickConfigParam:
//	case *anthropic.BetaComputerTripleClickConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsTripleClick) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsTripleClick) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserTripleClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerTripleClickConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsTripleClick) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserTripleClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerTripleClickConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetType() (res betaMessageCountTokensParamsToolUnionConfigsType) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.Type
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.Type
	}
	return res
}

// Can have the runtime types [*BetaBrowserTypeConfigParam],
// [*BetaComputerTypeConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsType struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserTypeConfigParam:
//	case *anthropic.BetaComputerTypeConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsType) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsType) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserTypeConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerTypeConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsType) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserTypeConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerTypeConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetWait() (res betaMessageCountTokensParamsToolUnionConfigsWait) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.Wait
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.Wait
	}
	return res
}

// Can have the runtime types [*BetaBrowserWaitConfigParam],
// [*BetaComputerWaitConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsWait struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserWaitConfigParam:
//	case *anthropic.BetaComputerWaitConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsWait) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsWait) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserWaitConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerWaitConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsWait) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserWaitConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerWaitConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u betaMessageCountTokensParamsToolUnionConfigs) GetZoom() (res betaMessageCountTokensParamsToolUnionConfigsZoom) {
	switch vt := u.any.(type) {
	case *BetaBrowserToolsetConfigsParam:
		res.any = &vt.Zoom
	case *BetaComputerToolsetConfigsParam:
		res.any = &vt.Zoom
	}
	return res
}

// Can have the runtime types [*BetaBrowserZoomConfigParam],
// [*BetaComputerZoomConfigParam]
type betaMessageCountTokensParamsToolUnionConfigsZoom struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *anthropic.BetaBrowserZoomConfigParam:
//	case *anthropic.BetaComputerZoomConfigParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u betaMessageCountTokensParamsToolUnionConfigsZoom) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsZoom) GetDeferLoading() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserZoomConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	case *BetaComputerZoomConfigParam:
		return paramutil.AddrIfPresent(vt.DeferLoading)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u betaMessageCountTokensParamsToolUnionConfigsZoom) GetEnabled() *bool {
	switch vt := u.any.(type) {
	case *BetaBrowserZoomConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	case *BetaComputerZoomConfigParam:
		return paramutil.AddrIfPresent(vt.Enabled)
	}
	return nil
}

// Returns a pointer to the underlying variant's AllowedDomains property, if
// present.
func (u BetaMessageCountTokensParamsToolUnion) GetAllowedDomains() []string {
	if vt := u.OfWebSearchTool20250305; vt != nil {
		return vt.AllowedDomains
	} else if vt := u.OfWebFetchTool20250910; vt != nil {
		return vt.AllowedDomains
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return vt.AllowedDomains
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return vt.AllowedDomains
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return vt.AllowedDomains
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return vt.AllowedDomains
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return vt.AllowedDomains
	}
	return nil
}

// Returns a pointer to the underlying variant's BlockedDomains property, if
// present.
func (u BetaMessageCountTokensParamsToolUnion) GetBlockedDomains() []string {
	if vt := u.OfWebSearchTool20250305; vt != nil {
		return vt.BlockedDomains
	} else if vt := u.OfWebFetchTool20250910; vt != nil {
		return vt.BlockedDomains
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return vt.BlockedDomains
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return vt.BlockedDomains
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return vt.BlockedDomains
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return vt.BlockedDomains
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return vt.BlockedDomains
	}
	return nil
}

// Returns a pointer to the underlying variant's UserLocation property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetUserLocation() *BetaUserLocationParam {
	if vt := u.OfWebSearchTool20250305; vt != nil {
		return &vt.UserLocation
	} else if vt := u.OfWebSearchTool20260209; vt != nil {
		return &vt.UserLocation
	} else if vt := u.OfWebSearchTool20260318; vt != nil {
		return &vt.UserLocation
	}
	return nil
}

// Returns a pointer to the underlying variant's Citations property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetCitations() *BetaCitationsConfigParam {
	if vt := u.OfWebFetchTool20250910; vt != nil {
		return &vt.Citations
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return &vt.Citations
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return &vt.Citations
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return &vt.Citations
	}
	return nil
}

// Returns a pointer to the underlying variant's URLSources property, if present.
func (u BetaMessageCountTokensParamsToolUnion) GetURLSources() *BetaWebFetchURLSourcesParam {
	if vt := u.OfWebFetchTool20250910; vt != nil {
		return &vt.URLSources
	} else if vt := u.OfWebFetchTool20260209; vt != nil {
		return &vt.URLSources
	} else if vt := u.OfWebFetchTool20260309; vt != nil {
		return &vt.URLSources
	} else if vt := u.OfWebFetchTool20260318; vt != nil {
		return &vt.URLSources
	}
	return nil
}
