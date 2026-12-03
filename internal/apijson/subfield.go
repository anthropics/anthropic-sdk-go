package apijson

import (
	"github.com/anthropics/anthropic-sdk-go/v2/packages/respjson"
	"reflect"
	"slices"
	"sync"
)

var subFieldIdxCache sync.Map // map[reflect.Type]map[string][]int

func subFieldIndexes(t reflect.Type) map[string][]int {
	if cached, ok := subFieldIdxCache.Load(t); ok {
		return cached.(map[string][]int)
	}
	indexes := map[string][]int{}
	if meta, ok := t.FieldByName("JSON"); ok {
		for _, field := range reflect.VisibleFields(meta.Type) {
			indexes[field.Name] = slices.Concat(meta.Index, field.Index)
		}
	}
	subFieldIdxCache.Store(t, indexes)
	return indexes
}

func getSubField(root reflect.Value, index []int, name string) reflect.Value {
	strct := root.FieldByIndex(index[:len(index)-1])
	if !strct.IsValid() {
		panic("couldn't find encapsulating struct for field " + name)
	}
	idx, ok := subFieldIndexes(strct.Type())[name]
	if !ok {
		return reflect.Value{}
	}
	return strct.FieldByIndex(idx)
}

func setMetadataSubField(root reflect.Value, index []int, name string, meta Field) {
	target := getSubField(root, index, name)
	if !target.IsValid() {
		return
	}

	if target.Type() == reflect.TypeOf(meta) {
		target.Set(reflect.ValueOf(meta))
	} else if respMeta := meta.toRespField(); target.Type() == reflect.TypeOf(respMeta) {
		target.Set(reflect.ValueOf(respMeta))
	}
}

func setMetadataExtraFields(root reflect.Value, index []int, name string, metaExtras map[string]Field) {
	target := getSubField(root, index, name)
	if !target.IsValid() {
		return
	}

	if target.Type() == reflect.TypeOf(metaExtras) {
		target.Set(reflect.ValueOf(metaExtras))
		return
	}

	newMap := make(map[string]respjson.Field, len(metaExtras))
	if target.Type() == reflect.TypeOf(newMap) {
		for k, v := range metaExtras {
			newMap[k] = v.toRespField()
		}
		target.Set(reflect.ValueOf(newMap))
	}
}

func (f Field) toRespField() respjson.Field {
	if f.IsMissing() {
		return respjson.Field{}
	} else if f.IsNull() {
		return respjson.NewField("null")
	} else if f.IsInvalid() {
		return respjson.NewInvalidField(f.raw)
	} else {
		return respjson.NewField(f.raw)
	}
}
