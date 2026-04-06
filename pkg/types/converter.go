package types

import "reflect"

type Registry interface {
	Register(from, to reflect.Type, fn ConvertFunc)
	RegisterFunc(fromType, toType any, fn ConvertFunc)
	AddFallback(fn FallbackFunc)
	PrependFallback(fn FallbackFunc)
	Lookup(from, to reflect.Type) (ConvertFunc, bool)
	Fallbacks() []FallbackFunc
}

type Converter interface {
	Convert(from any, toType reflect.Type) (any, error)
	ConvertTo(from any, toPtr any) error
	MustConvert(from any, toType reflect.Type) any
}
