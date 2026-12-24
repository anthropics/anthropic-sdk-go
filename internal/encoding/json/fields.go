// EDIT(begin): encode a struct without calling its MarshalJSON
package json

import "reflect"

// Fields encodes the struct that Ptr points to as if it had no MarshalJSON method.
type Fields struct{ Ptr any }

var fieldsType = reflect.TypeOf(Fields{})

func fieldsEncoder(e *encodeState, v reflect.Value, opts encOpts) {
	s := v.Field(0).Elem().Elem()
	structEncoder{fields: cachedTypeFields(s.Type())}.encode(e, s, opts)
}

// EDIT(end)
