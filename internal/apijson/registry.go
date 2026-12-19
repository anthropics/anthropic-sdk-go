package apijson

import "reflect"

var stringShorthands = map[reflect.Type]func(item any, s string){}

// RegisterStringShorthand decodes a JSON string as a []T of one item, for every
// T whose pointer implements the interface I. Registering each T instead would
// link it into programs that never use it.
func RegisterStringShorthand[I any](set func(item I, s string)) {
	typ := reflect.TypeOf((*I)(nil)).Elem()
	stringShorthands[typ] = func(item any, s string) { set(item.(I), s) }
}

func stringShorthandFor(t reflect.Type) func(item any, s string) {
	for iface, set := range stringShorthands {
		if t == reflect.SliceOf(t.Elem()) && reflect.PointerTo(t.Elem()).Implements(iface) {
			return set
		}
	}
	return nil
}
