package gv

import (
	"reflect"

	"github.com/gnemade360/go-gv/internal/core"
	"github.com/gnemade360/go-gv/pkg/types"
)

type GV = core.GV

type Option = core.Option

type TypeInferer = core.TypeInferer

type TypeInferer32 = core.TypeInferer32

type TypeInferer64 = core.TypeInferer64

type IGV = core.IGV

type ExpectingSliceError = core.ExpectingSliceError

type TypeMismatchedError = core.TypeMismatchedError

var (
	Bool    = types.Bool
	Int     = types.Int
	Int8    = types.Int8
	Int16   = types.Int16
	Int32   = types.Int32
	Int64   = types.Int64
	Uint    = types.Uint
	Uint8   = types.Uint8
	Uint16  = types.Uint16
	Uint32  = types.Uint32
	Uint64  = types.Uint64
	Float32 = types.Float32
	Float64 = types.Float64
	String  = types.String
)

func WithType(t reflect.Type) Option {
	return core.WithType(t)
}

func WithRegistry(registry types.Registry) Option {
	return core.WithRegistry(registry)
}

func WithTypeInferer(inferer TypeInferer) Option {
	return core.WithTypeInferer(inferer)
}

func WithTypeInferers(inferencers ...TypeInferer) Option {
	return core.WithTypeInferers(inferencers...)
}

func WithEagerMode(eager bool) Option {
	return core.WithEagerMode(eager)
}

func NewGV(i interface{}, opts ...Option) *GV {
	return core.NewGV(i, opts...)
}

func NewGVE(i interface{}, opts ...Option) (*GV, error) {
	return core.NewGVE(i, opts...)
}

func NewGVWithType(i interface{}, t reflect.Type) *GV {
	return core.NewGVWithType(i, t)
}

func NewGVWithTypeE(i interface{}, t reflect.Type) (*GV, error) {
	return core.NewGVWithTypeE(i, t)
}

func NewGVWithTypeInferer(i interface{}, inferers []TypeInferer) (*GV, error) {
	return core.NewGVWithTypeInferer(i, inferers)
}
