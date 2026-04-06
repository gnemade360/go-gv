package rgv

import (
	"github.com/gnemade360/go-gv/pkg/converter"
	"github.com/gnemade360/go-gv/pkg/types"
)

type ConvertFunc = types.ConvertFunc
type FallbackFunc = types.FallbackFunc
type Registry = types.Registry
type Converter = types.Converter

type ConversionRegistry = converter.ConversionRegistry

func NewRegistry() *ConversionRegistry {
	return converter.NewRegistry()
}
