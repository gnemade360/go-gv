package gvsafe

import (
	"reflect"

	"github.com/gnemade360/go-gv/internal/core"
	"github.com/gnemade360/go-gv/pkg/types"
)

type GVSafe = core.GV

type Option = core.Option

type TypeInferer = core.TypeInferer

type TypeInferer32 = core.TypeInferer32

type TypeInferer64 = core.TypeInferer64

type IGVSafe = core.IGV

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

func NewGVSafe(i interface{}, opts ...Option) *GVSafe {
	allOpts := append([]Option{core.WithLocker(core.NewMutexLocker())}, opts...)
	return core.NewGV(i, allOpts...)
}

func NewGVSafeE(i interface{}, opts ...Option) (*GVSafe, error) {
	allOpts := append([]Option{core.WithLocker(core.NewMutexLocker())}, opts...)
	return core.NewGVE(i, allOpts...)
}

func NewGVSafeWithType(i interface{}, t reflect.Type) *GVSafe {
	return NewGVSafe(i, WithType(t))
}

func NewGVSafeWithTypeE(i interface{}, t reflect.Type) (*GVSafe, error) {
	return NewGVSafeE(i, WithType(t))
}

func NewGVSafeWithTypeInferer(i interface{}, inferers []TypeInferer) (*GVSafe, error) {
	return NewGVSafeE(i, WithTypeInferers(inferers...))
}

func NewGVSafeCollectionE(v interface{}) ([]*GVSafe, error) {
	return core.NewGVCollectionE(v, core.NewMutexLocker())
}
