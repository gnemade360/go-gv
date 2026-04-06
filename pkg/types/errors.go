package types

import (
	"fmt"
	"reflect"
)

type ConversionError struct {
	From    reflect.Type
	To      reflect.Type
	Message string
	Cause   error
}

func (e *ConversionError) Error() string {
	fromStr := "nil"
	if e.From != nil {
		fromStr = e.From.String()
	}
	if e.Cause != nil {
		return fmt.Sprintf("cannot convert %s to %s: %s: %v", fromStr, e.To, e.Message, e.Cause)
	}
	return fmt.Sprintf("cannot convert %s to %s: %s", fromStr, e.To, e.Message)
}

func (e *ConversionError) Unwrap() error {
	return e.Cause
}
