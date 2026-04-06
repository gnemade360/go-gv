package errors

import (
	"fmt"
	"reflect"
)

type TypeMismatchedError struct {
	TypeExpected reflect.Type
	TypeOfValue  reflect.Type
}

func (g TypeMismatchedError) Error() string {
	return fmt.Sprintf("Generic value is holding %v, you requested %v", g.TypeExpected.Kind().String(), g.TypeOfValue.Kind().String())
}

type ExpectingSliceError struct {
}

func (e *ExpectingSliceError) Error() string {
	return "expecting slice, value is not a slice"
}
