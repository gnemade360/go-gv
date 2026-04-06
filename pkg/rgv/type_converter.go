package rgv

import (
	"github.com/gnemade360/go-gv/pkg/converter"
	"github.com/gnemade360/go-gv/pkg/types"
)

type ConversionError = types.ConversionError

type TypeConverter = converter.TypeConverter

func NewConverter(registry Registry) *TypeConverter {
	return converter.NewConverter(registry)
}
