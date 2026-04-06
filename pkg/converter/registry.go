package converter

import (
	"reflect"
	"sync"

	"github.com/gnemade360/go-gv/pkg/types"
)

var _ types.Registry = (*ConversionRegistry)(nil)

type typeKey struct {
	from reflect.Type
	to   reflect.Type
}

type ConversionRegistry struct {
	mu         sync.RWMutex
	converters map[typeKey]ConvertFunc
	fallbacks  []FallbackFunc
}

func NewRegistry() *ConversionRegistry {
	r := &ConversionRegistry{
		converters: make(map[typeKey]ConvertFunc),
		fallbacks:  make([]FallbackFunc, 0),
	}
	r.registerBuiltins()
	r.registerDefaultFallbacks()
	return r
}

func NewEmptyRegistry() *ConversionRegistry {
	return &ConversionRegistry{
		converters: make(map[typeKey]ConvertFunc),
		fallbacks:  make([]FallbackFunc, 0),
	}
}

func (r *ConversionRegistry) Register(from, to reflect.Type, fn ConvertFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.converters[typeKey{from: from, to: to}] = fn
}

func (r *ConversionRegistry) RegisterFunc(fromType, toType any, fn ConvertFunc) {
	r.Register(reflect.TypeOf(fromType), reflect.TypeOf(toType), fn)
}

func (r *ConversionRegistry) AddFallback(fn FallbackFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fallbacks = append(r.fallbacks, fn)
}

func (r *ConversionRegistry) PrependFallback(fn FallbackFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fallbacks = append([]FallbackFunc{fn}, r.fallbacks...)
}

func (r *ConversionRegistry) Lookup(from, to reflect.Type) (ConvertFunc, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	fn, ok := r.converters[typeKey{from: from, to: to}]
	return fn, ok
}

func (r *ConversionRegistry) Fallbacks() []FallbackFunc {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]FallbackFunc, len(r.fallbacks))
	copy(result, r.fallbacks)
	return result
}
