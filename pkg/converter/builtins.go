package converter

import (
	"reflect"
	"strconv"
)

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

func (r *ConversionRegistry) registerBuiltins() {
	r.registerStringToNumeric()
	r.registerStringToBool()
	r.registerNumericToString()
	r.registerBoolToString()
	r.registerBoolToNumeric()
	r.registerNumericToBool()
	r.registerNumericToNumeric()
}

func (r *ConversionRegistry) registerStringToNumeric() {
	intTypes := []reflect.Type{typeInt, typeInt8, typeInt16, typeInt32, typeInt64}
	uintTypes := []reflect.Type{typeUint, typeUint8, typeUint16, typeUint32, typeUint64}
	floatTypes := []reflect.Type{typeFloat32, typeFloat64}

	for _, t := range intTypes {
		toType := t
		r.Register(typeString, toType, func(from any) (any, error) {
			s := from.(string)
			i, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				return nil, &ConversionError{From: typeString, To: toType, Message: "parse error", Cause: err}
			}
			return reflect.ValueOf(i).Convert(toType).Interface(), nil
		})
	}

	for _, t := range uintTypes {
		toType := t
		r.Register(typeString, toType, func(from any) (any, error) {
			s := from.(string)
			i, err := strconv.ParseUint(s, 10, 64)
			if err != nil {
				return nil, &ConversionError{From: typeString, To: toType, Message: "parse error", Cause: err}
			}
			return reflect.ValueOf(i).Convert(toType).Interface(), nil
		})
	}

	for _, t := range floatTypes {
		toType := t
		bitSize := 32
		if toType == typeFloat64 {
			bitSize = 64
		}
		r.Register(typeString, toType, func(from any) (any, error) {
			s := from.(string)
			f, err := strconv.ParseFloat(s, bitSize)
			if err != nil {
				return nil, &ConversionError{From: typeString, To: toType, Message: "parse error", Cause: err}
			}
			return reflect.ValueOf(f).Convert(toType).Interface(), nil
		})
	}
}

func (r *ConversionRegistry) registerStringToBool() {
	r.Register(typeString, typeBool, func(from any) (any, error) {
		s := from.(string)
		b, err := strconv.ParseBool(s)
		if err != nil {
			return nil, &ConversionError{From: typeString, To: typeBool, Message: "parse error", Cause: err}
		}
		return b, nil
	})
}

func (r *ConversionRegistry) registerNumericToString() {
	intTypes := []reflect.Type{typeInt, typeInt8, typeInt16, typeInt32, typeInt64}
	uintTypes := []reflect.Type{typeUint, typeUint8, typeUint16, typeUint32, typeUint64}

	for _, t := range intTypes {
		fromType := t
		r.Register(fromType, typeString, func(from any) (any, error) {
			v := reflect.ValueOf(from).Int()
			return strconv.FormatInt(v, 10), nil
		})
	}

	for _, t := range uintTypes {
		fromType := t
		r.Register(fromType, typeString, func(from any) (any, error) {
			v := reflect.ValueOf(from).Uint()
			return strconv.FormatUint(v, 10), nil
		})
	}

	r.Register(typeFloat32, typeString, func(from any) (any, error) {
		return strconv.FormatFloat(float64(from.(float32)), 'f', -1, 32), nil
	})

	r.Register(typeFloat64, typeString, func(from any) (any, error) {
		return strconv.FormatFloat(from.(float64), 'f', -1, 64), nil
	})
}

func (r *ConversionRegistry) registerBoolToString() {
	r.Register(typeBool, typeString, func(from any) (any, error) {
		return strconv.FormatBool(from.(bool)), nil
	})
}

func (r *ConversionRegistry) registerBoolToNumeric() {
	numericTypes := []reflect.Type{
		typeInt, typeInt8, typeInt16, typeInt32, typeInt64,
		typeUint, typeUint8, typeUint16, typeUint32, typeUint64,
		typeFloat32, typeFloat64,
	}

	for _, t := range numericTypes {
		toType := t
		r.Register(typeBool, toType, func(from any) (any, error) {
			b := from.(bool)
			var v int64
			if b {
				v = 1
			}
			return reflect.ValueOf(v).Convert(toType).Interface(), nil
		})
	}
}

func (r *ConversionRegistry) registerNumericToBool() {
	intTypes := []reflect.Type{typeInt, typeInt8, typeInt16, typeInt32, typeInt64}
	uintTypes := []reflect.Type{typeUint, typeUint8, typeUint16, typeUint32, typeUint64}
	floatTypes := []reflect.Type{typeFloat32, typeFloat64}

	for _, t := range intTypes {
		fromType := t
		r.Register(fromType, typeBool, func(from any) (any, error) {
			return reflect.ValueOf(from).Int() != 0, nil
		})
	}

	for _, t := range uintTypes {
		fromType := t
		r.Register(fromType, typeBool, func(from any) (any, error) {
			return reflect.ValueOf(from).Uint() != 0, nil
		})
	}

	for _, t := range floatTypes {
		fromType := t
		r.Register(fromType, typeBool, func(from any) (any, error) {
			return reflect.ValueOf(from).Float() != 0, nil
		})
	}
}

func (r *ConversionRegistry) registerNumericToNumeric() {
	allNumeric := []reflect.Type{
		typeInt, typeInt8, typeInt16, typeInt32, typeInt64,
		typeUint, typeUint8, typeUint16, typeUint32, typeUint64,
		typeFloat32, typeFloat64,
	}

	for _, from := range allNumeric {
		for _, to := range allNumeric {
			if from == to {
				continue
			}
			fromType, toType := from, to
			r.Register(fromType, toType, func(from any) (any, error) {
				return reflect.ValueOf(from).Convert(toType).Interface(), nil
			})
		}
	}
}
