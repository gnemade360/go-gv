package types

import "reflect"

type ConvertFunc func(from any) (any, error)

type FallbackFunc func(from any, toType reflect.Type) (any, bool, error)
