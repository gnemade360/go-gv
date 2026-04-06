package core

import (
	"reflect"

	"github.com/gnemade360/go-gv/pkg/types"
)

type Option func(*GV)

func WithType(t reflect.Type) Option {
	return func(gv *GV) {
		gv.typ = t
	}
}

func WithRegistry(registry types.Registry) Option {
	return func(gv *GV) {
		gv.registry = registry
	}
}

func WithTypeInferer(inf TypeInferer) Option {
	return func(gv *GV) {
		if gv.typeInferers == nil {
			gv.typeInferers = make([]TypeInferer, 0, 1)
		}
		gv.typeInferers = append(gv.typeInferers, inf)
	}
}

func WithTypeInferers(infs ...TypeInferer) Option {
	return func(gv *GV) {
		gv.typeInferers = infs
	}
}

func WithEagerMode(eager bool) Option {
	return func(gv *GV) {
		gv.eagerMode = eager
	}
}

func WithLocker(l Locker) Option {
	return func(gv *GV) {
		gv.store.SetLocker(l)
	}
}
