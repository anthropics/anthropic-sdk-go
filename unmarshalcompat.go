package anthropic

import "github.com/anthropics/anthropic-sdk-go/v2/internal/apijson"

// textSetter is an item of a list that the API also accepts as a plain string.
type textSetter interface{ setText(string) }

func init() { apijson.RegisterStringShorthand(textSetter.setText) }

func (r *TextBlockParam) setText(s string) { r.Text = s }

func (u *ContentBlockParamUnion) setText(s string) {
	u.OfText = &TextBlockParam{Text: s, Type: "text"}
}

func (u *ToolResultBlockParamContentUnion) setText(s string) {
	u.OfText = &TextBlockParam{Text: s, Type: "text"}
}

func (r *BetaTextBlockParam) setText(s string) { r.Text = s }

func (u *BetaContentBlockParamUnion) setText(s string) {
	u.OfText = &BetaTextBlockParam{Text: s}
}

func (u *BetaSystemMessageParamContentUnion) setText(s string) {
	u.OfText = &BetaTextBlockParam{Text: s}
}

func (u *BetaToolResultBlockParamContentUnion) setText(s string) {
	u.OfText = &BetaTextBlockParam{Text: s}
}
