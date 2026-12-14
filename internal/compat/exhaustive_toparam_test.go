package compat

import (
	"bytes"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

// TestToParamExhaustive checks that ToParam keeps all the data of every content
// block the API can return. Blocks are synthesized in synthetic_test.go. A
// response field with no request counterpart is skipped; when codegen adds one,
// convert it in ToParam if a request can carry it, else add it to skipped below.
func TestToParamExhaustive(t *testing.T) {
	skipped := []string{
		"CitationCharLocation.file_id", "CitationContentBlockLocation.file_id", "CitationPageLocation.file_id",
	}
	betaSkipped := []string{
		"BetaCitationCharLocation.file_id", "BetaCitationContentBlockLocation.file_id", "BetaCitationPageLocation.file_id",
	}
	rawContent := []string{"TextEditorCodeExecutionToolResultBlock", "WebFetchToolResultBlock"}
	for _, tt := range []struct {
		name     string
		response reflect.Type
		request  reflect.Type
		skipped  []string
		toParam  func([]byte) (any, error)
	}{
		{
			"content blocks",
			reflect.TypeFor[anthropic.ContentBlockUnion](),
			reflect.TypeFor[anthropic.ContentBlockParamUnion](),
			skipped,
			func(wire []byte) (any, error) {
				var block anthropic.ContentBlockUnion
				if err := json.Unmarshal(wire, &block); err != nil {
					return nil, err
				}
				return block.ToParam(), nil
			},
		},
		{
			"beta content blocks",
			reflect.TypeFor[anthropic.BetaContentBlockUnion](),
			reflect.TypeFor[anthropic.BetaContentBlockParamUnion](),
			betaSkipped,
			func(wire []byte) (any, error) {
				var block anthropic.BetaContentBlockUnion
				if err := json.Unmarshal(wire, &block); err != nil {
					return nil, err
				}
				return block.ToParam(), nil
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synth := newSynthesizer(t, tt.request)
			for _, v := range unionVariants(tt.response) {
				for _, s := range synth.responseShapes(v.Type) {
					t.Run(v.Type.Name()+"/"+s.Name, func(t *testing.T) {
						wire, err := json.Marshal(s.Value)
						if err != nil {
							t.Fatalf("Failed to marshal shape: %v", err)
						}
						param, err := tt.toParam(wire)
						if err != nil {
							t.Fatalf("Failed to unmarshal %s: %v", wire, err)
						}
						want := comparableJSON(t, wire)
						if got := requestJSON(t, param); !bytes.Equal(got, want) {
							t.Errorf("ToParam changed the block\n want: %s\n  got: %s", want, got)
						}
						if sendsRawContent(param) && !slices.Contains(rawContent, strings.TrimPrefix(v.Type.Name(), "Beta")) {
							t.Errorf("known content is sent as raw JSON, which drops edits: add a case to %s.ToParam", v.Type.Name())
						}

						block := reflect.New(tt.response).Interface()
						_ = json.Unmarshal(wire, block)
						saved, _ := json.Marshal(block)
						reloaded, err := tt.toParam(saved)
						if err != nil {
							t.Fatalf("Failed to reload %s: %v", saved, err)
						}
						if keys := extraFieldKeys(reflect.ValueOf(reloaded)); len(keys) > 0 {
							t.Errorf("a saved and reloaded block sends %q: make isReloadedUnion recognize one of them", keys)
						}
					})
				}
			}
			got := slices.Collect(maps.Keys(synth.skipped))
			if extra := diff(got, tt.skipped); len(extra) > 0 {
				t.Errorf("new response fields with no request counterpart %q: list them here if no request can carry them", extra)
			}
			if stale := diff(tt.skipped, got); len(stale) > 0 {
				t.Errorf("listed fields no longer skipped %q: remove them", stale)
			}
		})
	}
}

func extraFieldKeys(v reflect.Value) (keys []string) {
	switch v = reflect.Indirect(v); v.Kind() {
	case reflect.Slice:
		for i := range v.Len() {
			keys = append(keys, extraFieldKeys(v.Index(i))...)
		}
	case reflect.Struct:
		if p, ok := v.Interface().(interface{ ExtraFields() map[string]any }); ok {
			keys = slices.Sorted(maps.Keys(p.ExtraFields()))
		}
		for i := range v.NumField() {
			if v.Field(i).CanInterface() {
				keys = append(keys, extraFieldKeys(v.Field(i))...)
			}
		}
	}
	return keys
}

func sendsRawContent(block any) bool {
	union := reflect.ValueOf(block)
	for i := range union.NumField() {
		if variant := union.Field(i); variant.Kind() == reflect.Pointer && !variant.IsNil() {
			if content := variant.Elem().FieldByName("Content"); content.IsValid() {
				overrides := content.MethodByName("Overrides")
				return overrides.IsValid() && overrides.Call(nil)[1].Bool()
			}
		}
	}
	return false
}
