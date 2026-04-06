package core

import (
	"fmt"
	"reflect"

	"github.com/gnemade360/go-gv/internal/locker"
	"github.com/gnemade360/go-gv/internal/store"
	"github.com/gnemade360/go-gv/pkg/converter"
	"github.com/gnemade360/go-gv/pkg/errors"
	"github.com/gnemade360/go-gv/pkg/inferer"
	"github.com/gnemade360/go-gv/pkg/types"
)

type TypeInferer = inferer.TypeInferer
type TypeInferer32 = inferer.TypeInferer32
type TypeInferer64 = inferer.TypeInferer64
type ExpectingSliceError = errors.ExpectingSliceError
type TypeMismatchedError = errors.TypeMismatchedError
type Locker = locker.Locker
type NoopLocker = locker.NoopLocker
type MutexLocker = locker.MutexLocker

func NewNoopLocker() NoopLocker {
	return locker.NewNoopLocker()
}

func NewMutexLocker() *MutexLocker {
	return locker.NewMutexLocker()
}

type GV struct {
	value interface{}
	typ   reflect.Type

	registry     types.Registry
	typeInferers []TypeInferer
	eagerMode    bool

	store store.Store
}

func (gv *GV) Bool() bool {
	gv.store.RLock()
	cached := gv.store.GetBool()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetBool() != nil {
		return *gv.store.GetBool()
	}

	val := converter.To[bool](gv.value)
	gv.store.SetBool(&val)
	return val
}

func (gv *GV) BoolE() (bool, error) {
	gv.store.RLock()
	cached := gv.store.GetBool()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetBool() != nil {
		return *gv.store.GetBool(), nil
	}

	val, err := converter.ToE[bool](gv.value)
	if err == nil {
		gv.store.SetBool(&val)
	}
	return val, err
}

func (gv *GV) String() string {
	gv.store.RLock()
	cached := gv.store.GetString()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetString() != nil {
		return *gv.store.GetString()
	}

	val := converter.To[string](gv.value)
	gv.store.SetString(&val)
	return val
}

func (gv *GV) StringE() (string, error) {
	gv.store.RLock()
	cached := gv.store.GetString()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetString() != nil {
		return *gv.store.GetString(), nil
	}

	val, err := converter.ToE[string](gv.value)
	if err == nil {
		gv.store.SetString(&val)
	}
	return val, err
}

func (gv *GV) Float32() float32 {
	gv.store.RLock()
	cached := gv.store.GetFloat32()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetFloat32() != nil {
		return *gv.store.GetFloat32()
	}

	val := converter.To[float32](gv.value)
	gv.store.SetFloat32(&val)
	return val
}

func (gv *GV) Float32E() (float32, error) {
	gv.store.RLock()
	cached := gv.store.GetFloat32()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetFloat32() != nil {
		return *gv.store.GetFloat32(), nil
	}

	val, err := converter.ToE[float32](gv.value)
	if err == nil {
		gv.store.SetFloat32(&val)
	}
	return val, err
}

func (gv *GV) Float64() float64 {
	gv.store.RLock()
	cached := gv.store.GetFloat64()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetFloat64() != nil {
		return *gv.store.GetFloat64()
	}

	val := converter.To[float64](gv.value)
	gv.store.SetFloat64(&val)
	return val
}

func (gv *GV) Float64E() (float64, error) {
	gv.store.RLock()
	cached := gv.store.GetFloat64()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetFloat64() != nil {
		return *gv.store.GetFloat64(), nil
	}

	val, err := converter.ToE[float64](gv.value)
	if err == nil {
		gv.store.SetFloat64(&val)
	}
	return val, err
}

func (gv *GV) Int() int {
	gv.store.RLock()
	cached := gv.store.GetInt()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetInt() != nil {
		return *gv.store.GetInt()
	}

	val := converter.To[int](gv.value)
	gv.store.SetInt(&val)
	return val
}

func (gv *GV) IntE() (int, error) {
	gv.store.RLock()
	cached := gv.store.GetInt()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetInt() != nil {
		return *gv.store.GetInt(), nil
	}

	val, err := converter.ToE[int](gv.value)
	if err == nil {
		gv.store.SetInt(&val)
	}
	return val, err
}

func (gv *GV) Int8() int8 {
	gv.store.RLock()
	cached := gv.store.GetInt8()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetInt8() != nil {
		return *gv.store.GetInt8()
	}

	val := converter.To[int8](gv.value)
	gv.store.SetInt8(&val)
	return val
}

func (gv *GV) Int8E() (int8, error) {
	gv.store.RLock()
	cached := gv.store.GetInt8()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetInt8() != nil {
		return *gv.store.GetInt8(), nil
	}

	val, err := converter.ToE[int8](gv.value)
	if err == nil {
		gv.store.SetInt8(&val)
	}
	return val, err
}

func (gv *GV) Int16() int16 {
	gv.store.RLock()
	cached := gv.store.GetInt16()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetInt16() != nil {
		return *gv.store.GetInt16()
	}

	val := converter.To[int16](gv.value)
	gv.store.SetInt16(&val)
	return val
}

func (gv *GV) Int16E() (int16, error) {
	gv.store.RLock()
	cached := gv.store.GetInt16()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetInt16() != nil {
		return *gv.store.GetInt16(), nil
	}

	val, err := converter.ToE[int16](gv.value)
	if err == nil {
		gv.store.SetInt16(&val)
	}
	return val, err
}

func (gv *GV) Int32() int32 {
	gv.store.RLock()
	cached := gv.store.GetInt32()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetInt32() != nil {
		return *gv.store.GetInt32()
	}

	val := converter.To[int32](gv.value)
	gv.store.SetInt32(&val)
	return val
}

func (gv *GV) Int32E() (int32, error) {
	gv.store.RLock()
	cached := gv.store.GetInt32()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetInt32() != nil {
		return *gv.store.GetInt32(), nil
	}

	val, err := converter.ToE[int32](gv.value)
	if err == nil {
		gv.store.SetInt32(&val)
	}
	return val, err
}

func (gv *GV) Int64() int64 {
	gv.store.RLock()
	cached := gv.store.GetInt64()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetInt64() != nil {
		return *gv.store.GetInt64()
	}

	val := converter.To[int64](gv.value)
	gv.store.SetInt64(&val)
	return val
}

func (gv *GV) Int64E() (int64, error) {
	gv.store.RLock()
	cached := gv.store.GetInt64()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetInt64() != nil {
		return *gv.store.GetInt64(), nil
	}

	val, err := converter.ToE[int64](gv.value)
	if err == nil {
		gv.store.SetInt64(&val)
	}
	return val, err
}

func (gv *GV) Uint() uint {
	gv.store.RLock()
	cached := gv.store.GetUint()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetUint() != nil {
		return *gv.store.GetUint()
	}

	val := converter.To[uint](gv.value)
	gv.store.SetUint(&val)
	return val
}

func (gv *GV) UintE() (uint, error) {
	gv.store.RLock()
	cached := gv.store.GetUint()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetUint() != nil {
		return *gv.store.GetUint(), nil
	}

	val, err := converter.ToE[uint](gv.value)
	if err == nil {
		gv.store.SetUint(&val)
	}
	return val, err
}

func (gv *GV) Uint8() uint8 {
	gv.store.RLock()
	cached := gv.store.GetUint8()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetUint8() != nil {
		return *gv.store.GetUint8()
	}

	val := converter.To[uint8](gv.value)
	gv.store.SetUint8(&val)
	return val
}

func (gv *GV) Uint8E() (uint8, error) {
	gv.store.RLock()
	cached := gv.store.GetUint8()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetUint8() != nil {
		return *gv.store.GetUint8(), nil
	}

	val, err := converter.ToE[uint8](gv.value)
	if err == nil {
		gv.store.SetUint8(&val)
	}
	return val, err
}

func (gv *GV) Uint16() uint16 {
	gv.store.RLock()
	cached := gv.store.GetUint16()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetUint16() != nil {
		return *gv.store.GetUint16()
	}

	val := converter.To[uint16](gv.value)
	gv.store.SetUint16(&val)
	return val
}

func (gv *GV) Uint16E() (uint16, error) {
	gv.store.RLock()
	cached := gv.store.GetUint16()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetUint16() != nil {
		return *gv.store.GetUint16(), nil
	}

	val, err := converter.ToE[uint16](gv.value)
	if err == nil {
		gv.store.SetUint16(&val)
	}
	return val, err
}

func (gv *GV) Uint32() uint32 {
	gv.store.RLock()
	cached := gv.store.GetUint32()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetUint32() != nil {
		return *gv.store.GetUint32()
	}

	val := converter.To[uint32](gv.value)
	gv.store.SetUint32(&val)
	return val
}

func (gv *GV) Uint32E() (uint32, error) {
	gv.store.RLock()
	cached := gv.store.GetUint32()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetUint32() != nil {
		return *gv.store.GetUint32(), nil
	}

	val, err := converter.ToE[uint32](gv.value)
	if err == nil {
		gv.store.SetUint32(&val)
	}
	return val, err
}

func (gv *GV) Uint64() uint64 {
	gv.store.RLock()
	cached := gv.store.GetUint64()
	gv.store.RUnlock()

	if cached != nil {
		return *cached
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetUint64() != nil {
		return *gv.store.GetUint64()
	}

	val := converter.To[uint64](gv.value)
	gv.store.SetUint64(&val)
	return val
}

func (gv *GV) Uint64E() (uint64, error) {
	gv.store.RLock()
	cached := gv.store.GetUint64()
	gv.store.RUnlock()

	if cached != nil {
		return *cached, nil
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if gv.store.GetUint64() != nil {
		return *gv.store.GetUint64(), nil
	}

	val, err := converter.ToE[uint64](gv.value)
	if err == nil {
		gv.store.SetUint64(&val)
	}
	return val, err
}

func (gv *GV) Raw() interface{} { return gv.value }

func (gv *GV) Slice() []*GV {
	gv.store.RLock()
	cached := gv.store.GetValues()
	gv.store.RUnlock()

	if cached != nil {
		if gvs, ok := cached.(*[]*GV); ok {
			return *gvs
		}
	}

	gv.store.Lock()
	defer gv.store.Unlock()

	if cached := gv.store.GetValues(); cached != nil {
		if gvs, ok := cached.(*[]*GV); ok {
			return *gvs
		}
	}

	gvs, err := NewGVCollectionE(gv.value, gv.store.GetLocker())
	if err != nil {
		return nil
	}
	gv.store.SetValues(&gvs)
	return gvs
}

func (gv *GV) Type() reflect.Type { return gv.typ }

func (gv *GV) GetType() reflect.Type {
	return gv.typ
}

func (gv *GV) SetType(t reflect.Type) {
	gv.typ = t
}

func (gv *GV) Registry() types.Registry {
	return gv.registry
}

func (gv *GV) SetRegistry(registry types.Registry) {
	gv.registry = registry
}

func (gv *GV) SetValueByType(value interface{}, t reflect.Type) error {
	return gv.SetAfterConvert(value, t)
}

func (gv *GV) SetValue(m interface{}) error {
	if m == nil {
		return fmt.Errorf("value is nil")
	}
	var t reflect.Type = nil
	if gv.typeInferers != nil {
		for _, inf := range gv.typeInferers {
			t = inf.InferTypeByValue(m)
		}
	}
	return gv.SetAfterConvert(m, t)
}

func (gv *GV) GetValue() interface{} {
	return gv.value
}

func (gv *GV) SetAfterConvert(m interface{}, t reflect.Type) error {
	if m == nil {
		return fmt.Errorf("value is nil")
	}

	if t == nil {
		t = reflect.TypeOf(m)
	}

	l := gv.store.GetLocker()
	gv.store = store.NewStore(l)
	gv.value = m
	gv.typ = t

	if gv.eagerMode {
		gv.precomputeAllValues()
	}

	return nil
}

func (gv *GV) precomputeAllValues() {
	gv.store.Lock()
	defer gv.store.Unlock()

	kind := gv.typ.Kind()

	if kind == reflect.Slice {
		if gvs, err := NewGVCollectionE(gv.value, gv.store.GetLocker()); err == nil {
			gv.store.SetValues(&gvs)
		}
		return
	}

	val := converter.To[string](gv.value)
	gv.store.SetString(&val)

	if b, err := converter.ToE[bool](gv.value); err == nil {
		gv.store.SetBool(&b)
	}
	if i, err := converter.ToE[int](gv.value); err == nil {
		gv.store.SetInt(&i)
	}
	if i8, err := converter.ToE[int8](gv.value); err == nil {
		gv.store.SetInt8(&i8)
	}
	if i16, err := converter.ToE[int16](gv.value); err == nil {
		gv.store.SetInt16(&i16)
	}
	if i32, err := converter.ToE[int32](gv.value); err == nil {
		gv.store.SetInt32(&i32)
	}
	if i64, err := converter.ToE[int64](gv.value); err == nil {
		gv.store.SetInt64(&i64)
	}
	if u, err := converter.ToE[uint](gv.value); err == nil {
		gv.store.SetUint(&u)
	}
	if u8, err := converter.ToE[uint8](gv.value); err == nil {
		gv.store.SetUint8(&u8)
	}
	if u16, err := converter.ToE[uint16](gv.value); err == nil {
		gv.store.SetUint16(&u16)
	}
	if u32, err := converter.ToE[uint32](gv.value); err == nil {
		gv.store.SetUint32(&u32)
	}
	if u64, err := converter.ToE[uint64](gv.value); err == nil {
		gv.store.SetUint64(&u64)
	}
	if f32, err := converter.ToE[float32](gv.value); err == nil {
		gv.store.SetFloat32(&f32)
	}
	if f64, err := converter.ToE[float64](gv.value); err == nil {
		gv.store.SetFloat64(&f64)
	}
}

func (gv *GV) Reset() {
	l := gv.store.GetLocker()
	gv.store = store.NewStore(l)
	gv.value = nil
	gv.typ = nil
}

func NewGVCollectionE(v interface{}, l Locker) ([]*GV, error) {
	if v == nil {
		return nil, &ExpectingSliceError{}
	}

	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice {
		return nil, &ExpectingSliceError{}
	}

	gvs := make([]*GV, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		gvs[i] = NewGVWithLocker(rv.Index(i).Interface(), l)
	}
	return gvs, nil
}

func NewGVWithLocker(i interface{}, l Locker) *GV {
	gv, _ := NewGVE(i, WithLocker(l))
	return gv
}

func NewGV(i interface{}, opts ...Option) *GV {
	gv, _ := NewGVE(i, opts...)
	return gv
}

func NewGVE(i interface{}, opts ...Option) (*GV, error) {
	ngv := &GV{
		store: store.NewStore(locker.NoopLocker{}),
	}

	for _, opt := range opts {
		opt(ngv)
	}

	var t reflect.Type
	if ngv.typ != nil {
		t = ngv.typ
	} else if ngv.typeInferers != nil {
		for _, inf := range ngv.typeInferers {
			t = inf.InferTypeByValue(i)
		}
	}

	if err := ngv.SetAfterConvert(i, t); err != nil {
		return nil, err
	}

	return ngv, nil
}

func NewGVWithType(i interface{}, t reflect.Type) *GV {
	return NewGV(i, WithType(t))
}

func NewGVWithTypeE(i interface{}, t reflect.Type) (*GV, error) {
	return NewGVE(i, WithType(t))
}

func NewGVWithTypeInferer(i interface{}, infs []TypeInferer) (*GV, error) {
	return NewGVE(i, WithTypeInferers(infs...))
}
