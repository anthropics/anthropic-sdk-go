package apijson_test

import (
	"encoding/json"
	"github.com/anthropics/anthropic-sdk-go/v2/internal/apijson"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"testing"
)

type StructWithNullExtraField struct {
	Results []string `json:"results" api:"required"`
	JSON    struct {
		Results     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

func (r *StructWithNullExtraField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func TestDecodeWithNullExtraField(t *testing.T) {
	raw := `{"something_else":null}`
	var dst *StructWithNullExtraField
	err := json.Unmarshal([]byte(raw), &dst)
	if err != nil {
		t.Fatalf("error: %s", err.Error())
	}
}

func TestFieldOfTheWrongTypeIsNotValid(t *testing.T) {
	var dst StructWithNullExtraField
	if err := json.Unmarshal([]byte(`{"results":12}`), &dst); err != nil {
		t.Fatalf("error: %s", err.Error())
	}
	if field := dst.JSON.Results; field.Valid() || field.Raw() != "12" {
		t.Fatalf("expected an invalid field with raw 12, got valid=%v raw=%q", field.Valid(), field.Raw())
	}
}
