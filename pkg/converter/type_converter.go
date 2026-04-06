package converter

import (
	"fmt"
	"reflect"

	"github.com/gnemade360/go-gv/pkg/types"
)

var _ types.Converter = (*TypeConverter)(nil)

type TypeConverter struct {
	registry Registry
}

func NewConverter(registry Registry) *TypeConverter {
	return &TypeConverter{registry: registry}
}

func (c *TypeConverter) Convert(from any, toType reflect.Type) (any, error) {
	if from == nil {
		return nil, &ConversionError{
			From:    nil,
			To:      toType,
			Message: "cannot convert nil",
		}
	}

	fromType := reflect.TypeOf(from)

	if fromType == toType {
		return from, nil
	}

	fn, ok := c.registry.Lookup(fromType, toType)
	if ok {
		return fn(from)
	}

	for _, fallback := range c.registry.Fallbacks() {
		result, handled, err := fallback(from, toType)
		if err != nil {
			return nil, err
		}
		if handled {
			return result, nil
		}
	}

	return nil, &ConversionError{
		From:    fromType,
		To:      toType,
		Message: "no converter registered",
	}
}

func (c *TypeConverter) ConvertTo(from any, toPtr any) error {
	toVal := reflect.ValueOf(toPtr)
	if toVal.Kind() != reflect.Ptr {
		return fmt.Errorf("toPtr must be a pointer")
	}

	result, err := c.Convert(from, toVal.Elem().Type())
	if err != nil {
		return err
	}

	toVal.Elem().Set(reflect.ValueOf(result))
	return nil
}

func (c *TypeConverter) MustConvert(from any, toType reflect.Type) any {
	result, err := c.Convert(from, toType)
	if err != nil {
		panic(err)
	}
	return result
}
