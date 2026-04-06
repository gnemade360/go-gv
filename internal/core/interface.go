package core

import (
	"reflect"

	"github.com/gnemade360/go-gv/pkg/types"
)

type IGV interface {
	GetType() reflect.Type
	SetType(p reflect.Type)
	SetValue(value interface{}) error
	SetValueByType(value interface{}, t reflect.Type) error
	GetValue() interface{}
	Registry() types.Registry
	SetRegistry(registry types.Registry)
}
