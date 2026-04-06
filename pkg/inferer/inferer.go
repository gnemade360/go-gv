package inferer

import (
	"reflect"

	"github.com/gnemade360/go-gv/pkg/types"
)

type TypeInferer interface {
	InferTypeByValue(p interface{}) reflect.Type
}

var inferTo32 = map[reflect.Kind]bool{
	reflect.Uint: true, reflect.Uint8: true, reflect.Uint16: true, reflect.Uint32: true, reflect.Uint64: true,
	reflect.Int: true, reflect.Int8: true, reflect.Int16: true,
}

type TypeInferer32 struct{}

func (g *TypeInferer32) InferTypeByValue(v interface{}) reflect.Type {
	if v == nil {
		return nil
	}
	if inferTo32[reflect.TypeOf(v).Kind()] {
		return types.Int32
	}
	return reflect.TypeOf(v)
}

var inferTo64 = map[reflect.Kind]bool{
	reflect.Uint: true, reflect.Uint8: true, reflect.Uint16: true, reflect.Uint32: true, reflect.Uint64: true,
	reflect.Int: true, reflect.Int8: true, reflect.Int16: true, reflect.Int32: true,
}

var inferFloatTo64 = map[reflect.Kind]bool{
	reflect.Float32: true,
}

type TypeInferer64 struct{}

func (g *TypeInferer64) InferTypeByValue(v interface{}) reflect.Type {
	if v == nil {
		return nil
	}
	kind := reflect.TypeOf(v).Kind()
	if inferTo64[kind] {
		return types.Int64
	}
	if inferFloatTo64[kind] {
		return types.Float64
	}
	return reflect.TypeOf(v)
}
