package converter

import (
	"reflect"
	"sync"

	"github.com/gnemade360/go-gv/pkg/types"
)

type Registry = types.Registry
type Converter = types.Converter
type ConvertFunc = types.ConvertFunc
type FallbackFunc = types.FallbackFunc
type ConversionError = types.ConversionError

var (
	defaultRegistry  *ConversionRegistry
	defaultConverter *TypeConverter
	initOnce         sync.Once
)

func initDefaults() {
	initOnce.Do(func() {
		defaultRegistry = NewRegistry()
		defaultConverter = NewConverter(defaultRegistry)
	})
}

func DefaultRegistry() *ConversionRegistry {
	initDefaults()
	return defaultRegistry
}

func DefaultConverter() *TypeConverter {
	initDefaults()
	return defaultConverter
}

func To[T any](from any) T {
	result, _ := ToE[T](from)
	return result
}

func ToE[T any](from any) (T, error) {
	initDefaults()
	var zero T
	toType := reflect.TypeOf(zero)
	if toType == nil {
		toType = reflect.TypeOf((*T)(nil)).Elem()
	}
	result, err := defaultConverter.Convert(from, toType)
	if err != nil {
		return zero, err
	}
	return result.(T), nil
}

func MustTo[T any](from any) T {
	result, err := ToE[T](from)
	if err != nil {
		panic(err)
	}
	return result
}

func Convert(from any, toType reflect.Type) (any, error) {
	initDefaults()
	return defaultConverter.Convert(from, toType)
}

func MustConvert(from any, toType reflect.Type) any {
	result, err := Convert(from, toType)
	if err != nil {
		panic(err)
	}
	return result
}
