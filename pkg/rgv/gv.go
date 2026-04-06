package rgv

import "reflect"

var (
	typeBool    = reflect.TypeOf(false)
	typeInt     = reflect.TypeOf(int(0))
	typeInt8    = reflect.TypeOf(int8(0))
	typeInt16   = reflect.TypeOf(int16(0))
	typeInt32   = reflect.TypeOf(int32(0))
	typeInt64   = reflect.TypeOf(int64(0))
	typeUint    = reflect.TypeOf(uint(0))
	typeUint8   = reflect.TypeOf(uint8(0))
	typeUint16  = reflect.TypeOf(uint16(0))
	typeUint32  = reflect.TypeOf(uint32(0))
	typeUint64  = reflect.TypeOf(uint64(0))
	typeFloat32 = reflect.TypeOf(float32(0))
	typeFloat64 = reflect.TypeOf(float64(0))
	typeString  = reflect.TypeOf("")
)

type GV struct {
	value     any
	converter Converter
}

func NewWithRegistry(value any, registry Registry) *GV {
	return &GV{
		value:     value,
		converter: NewConverter(registry),
	}
}

func NewWithConverter(value any, converter Converter) *GV {
	return &GV{
		value:     value,
		converter: converter,
	}
}

func (g *GV) Value() any {
	return g.value
}

func (g *GV) Set(value any) {
	g.value = value
}

func (g *GV) Converter() Converter {
	return g.converter
}

func (g *GV) SetConverter(converter Converter) {
	g.converter = converter
}

func (g *GV) To(toType reflect.Type) (any, error) {
	return g.converter.Convert(g.value, toType)
}

func (g *GV) MustTo(toType reflect.Type) any {
	return g.converter.MustConvert(g.value, toType)
}

func (g *GV) BoolE() (bool, error) {
	v, err := g.converter.Convert(g.value, typeBool)
	if err != nil {
		return false, err
	}
	return v.(bool), nil
}

func (g *GV) Bool() bool {
	v, _ := g.BoolE()
	return v
}

func (g *GV) IntE() (int, error) {
	v, err := g.converter.Convert(g.value, typeInt)
	if err != nil {
		return 0, err
	}
	return v.(int), nil
}

func (g *GV) Int() int {
	v, _ := g.IntE()
	return v
}

func (g *GV) Int8E() (int8, error) {
	v, err := g.converter.Convert(g.value, typeInt8)
	if err != nil {
		return 0, err
	}
	return v.(int8), nil
}

func (g *GV) Int8() int8 {
	v, _ := g.Int8E()
	return v
}

func (g *GV) Int16E() (int16, error) {
	v, err := g.converter.Convert(g.value, typeInt16)
	if err != nil {
		return 0, err
	}
	return v.(int16), nil
}

func (g *GV) Int16() int16 {
	v, _ := g.Int16E()
	return v
}

func (g *GV) Int32E() (int32, error) {
	v, err := g.converter.Convert(g.value, typeInt32)
	if err != nil {
		return 0, err
	}
	return v.(int32), nil
}

func (g *GV) Int32() int32 {
	v, _ := g.Int32E()
	return v
}

func (g *GV) Int64E() (int64, error) {
	v, err := g.converter.Convert(g.value, typeInt64)
	if err != nil {
		return 0, err
	}
	return v.(int64), nil
}

func (g *GV) Int64() int64 {
	v, _ := g.Int64E()
	return v
}

func (g *GV) UintE() (uint, error) {
	v, err := g.converter.Convert(g.value, typeUint)
	if err != nil {
		return 0, err
	}
	return v.(uint), nil
}

func (g *GV) Uint() uint {
	v, _ := g.UintE()
	return v
}

func (g *GV) Uint8E() (uint8, error) {
	v, err := g.converter.Convert(g.value, typeUint8)
	if err != nil {
		return 0, err
	}
	return v.(uint8), nil
}

func (g *GV) Uint8() uint8 {
	v, _ := g.Uint8E()
	return v
}

func (g *GV) Uint16E() (uint16, error) {
	v, err := g.converter.Convert(g.value, typeUint16)
	if err != nil {
		return 0, err
	}
	return v.(uint16), nil
}

func (g *GV) Uint16() uint16 {
	v, _ := g.Uint16E()
	return v
}

func (g *GV) Uint32E() (uint32, error) {
	v, err := g.converter.Convert(g.value, typeUint32)
	if err != nil {
		return 0, err
	}
	return v.(uint32), nil
}

func (g *GV) Uint32() uint32 {
	v, _ := g.Uint32E()
	return v
}

func (g *GV) Uint64E() (uint64, error) {
	v, err := g.converter.Convert(g.value, typeUint64)
	if err != nil {
		return 0, err
	}
	return v.(uint64), nil
}

func (g *GV) Uint64() uint64 {
	v, _ := g.Uint64E()
	return v
}

func (g *GV) Float32E() (float32, error) {
	v, err := g.converter.Convert(g.value, typeFloat32)
	if err != nil {
		return 0, err
	}
	return v.(float32), nil
}

func (g *GV) Float32() float32 {
	v, _ := g.Float32E()
	return v
}

func (g *GV) Float64E() (float64, error) {
	v, err := g.converter.Convert(g.value, typeFloat64)
	if err != nil {
		return 0, err
	}
	return v.(float64), nil
}

func (g *GV) Float64() float64 {
	v, _ := g.Float64E()
	return v
}

func (g *GV) StringE() (string, error) {
	v, err := g.converter.Convert(g.value, typeString)
	if err != nil {
		return "", err
	}
	return v.(string), nil
}

func (g *GV) String() string {
	v, _ := g.StringE()
	return v
}
