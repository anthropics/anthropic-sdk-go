package apijson

import (
	shimjson "github.com/anthropics/anthropic-sdk-go/v2/internal/encoding/json"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
)

// MarshalParam encodes the param struct that ptr points to. It is neither
// generic nor inlined, so that a binary holds one copy for all param types.
//
//go:noinline
func MarshalParam(metadata param.APIObject, ptr any) ([]byte, error) {
	return param.MarshalObject(metadata, shimjson.Fields{Ptr: ptr})
}
