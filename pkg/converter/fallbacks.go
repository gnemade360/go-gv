package converter

import (
	"encoding"
	"fmt"
	"reflect"
	"strconv"
)

func (r *ConversionRegistry) registerDefaultFallbacks() {
	r.AddFallback(assignableFallback)
	r.AddFallback(convertibleFallback)
	r.AddFallback(textUnmarshalerFallback)
	r.AddFallback(stringerFallback)
	r.AddFallback(numericKindFallback)
	r.AddFallback(stringParsingFallback)
}

func assignableFallback(from any, toType reflect.Type) (any, bool, error) {
	fromType := reflect.TypeOf(from)
	if fromType.AssignableTo(toType) {
		return from, true, nil
	}
	return nil, false, nil
}

func convertibleFallback(from any, toType reflect.Type) (any, bool, error) {
	fromType := reflect.TypeOf(from)
	if fromType.ConvertibleTo(toType) {
		converted := reflect.ValueOf(from).Convert(toType).Interface()
		return converted, true, nil
	}
	return nil, false, nil
}

var textUnmarshalerType = reflect.TypeOf((*encoding.TextUnmarshaler)(nil)).Elem()

func textUnmarshalerFallback(from any, toType reflect.Type) (any, bool, error) {
	fromStr, ok := from.(string)
	if !ok {
		if s, ok := from.(fmt.Stringer); ok {
			fromStr = s.String()
		} else {
			return nil, false, nil
		}
	}

	if reflect.PointerTo(toType).Implements(textUnmarshalerType) {
		newVal := reflect.New(toType)
		unmarshaler := newVal.Interface().(encoding.TextUnmarshaler)
		if err := unmarshaler.UnmarshalText([]byte(fromStr)); err != nil {
			return nil, true, &ConversionError{
				From:    reflect.TypeOf(from),
				To:      toType,
				Message: "TextUnmarshaler failed",
				Cause:   err,
			}
		}
		return newVal.Elem().Interface(), true, nil
	}

	return nil, false, nil
}

var stringerType = reflect.TypeOf((*fmt.Stringer)(nil)).Elem()

func stringerFallback(from any, toType reflect.Type) (any, bool, error) {
	if toType != typeString {
		return nil, false, nil
	}

	fromType := reflect.TypeOf(from)
	if fromType.Implements(stringerType) {
		return from.(fmt.Stringer).String(), true, nil
	}

	if reflect.PointerTo(fromType).Implements(stringerType) {
		ptr := reflect.New(fromType)
		ptr.Elem().Set(reflect.ValueOf(from))
		return ptr.Interface().(fmt.Stringer).String(), true, nil
	}

	return nil, false, nil
}

var numericKinds = map[reflect.Kind]bool{
	reflect.Int: true, reflect.Int8: true, reflect.Int16: true, reflect.Int32: true, reflect.Int64: true,
	reflect.Uint: true, reflect.Uint8: true, reflect.Uint16: true, reflect.Uint32: true, reflect.Uint64: true,
	reflect.Float32: true, reflect.Float64: true,
}

func numericKindFallback(from any, toType reflect.Type) (any, bool, error) {
	fromVal := reflect.ValueOf(from)
	fromKind := fromVal.Kind()
	toKind := toType.Kind()

	if !numericKinds[fromKind] || !numericKinds[toKind] {
		return nil, false, nil
	}

	var intermediate any
	intermediate = toFloat64(fromVal, fromKind)
	result := convertFloat64To(intermediate.(float64), toType, toKind)
	return result, true, nil
}

func toFloat64(v reflect.Value, k reflect.Kind) float64 {
	if k >= reflect.Int && k <= reflect.Int64 {
		return float64(v.Int())
	}
	if k >= reflect.Uint && k <= reflect.Uint64 {
		return float64(v.Uint())
	}
	return v.Float()
}

func convertFloat64To(f float64, toType reflect.Type, toKind reflect.Kind) any {
	if toKind >= reflect.Int && toKind <= reflect.Int64 {
		return reflect.ValueOf(int64(f)).Convert(toType).Interface()
	}
	if toKind >= reflect.Uint && toKind <= reflect.Uint64 {
		return reflect.ValueOf(uint64(f)).Convert(toType).Interface()
	}
	return reflect.ValueOf(f).Convert(toType).Interface()
}

type stringParser func(s string) (any, error)

var stringParsers = map[reflect.Kind]stringParser{
	reflect.Int:     parseInt,
	reflect.Int8:    parseInt,
	reflect.Int16:   parseInt,
	reflect.Int32:   parseInt,
	reflect.Int64:   parseInt,
	reflect.Uint:    parseUint,
	reflect.Uint8:   parseUint,
	reflect.Uint16:  parseUint,
	reflect.Uint32:  parseUint,
	reflect.Uint64:  parseUint,
	reflect.Float32: parseFloat32,
	reflect.Float64: parseFloat64,
	reflect.Bool:    parseBool,
}

func parseInt(s string) (any, error)     { return strconv.ParseInt(s, 10, 64) }
func parseUint(s string) (any, error)    { return strconv.ParseUint(s, 10, 64) }
func parseFloat32(s string) (any, error) { return strconv.ParseFloat(s, 32) }
func parseFloat64(s string) (any, error) { return strconv.ParseFloat(s, 64) }
func parseBool(s string) (any, error)    { return strconv.ParseBool(s) }

func stringParsingFallback(from any, toType reflect.Type) (any, bool, error) {
	var s string
	if str, ok := from.(string); ok {
		s = str
	} else if b, ok := from.([]byte); ok {
		s = string(b)
	} else if stringer, ok := from.(fmt.Stringer); ok {
		s = stringer.String()
	} else {
		return nil, false, nil
	}

	toKind := toType.Kind()
	parser, ok := stringParsers[toKind]
	if !ok {
		return nil, false, nil
	}

	parsed, err := parser(s)
	if err != nil {
		return nil, true, &ConversionError{
			From:    reflect.TypeOf(from),
			To:      toType,
			Message: "cannot parse string",
			Cause:   err,
		}
	}

	return reflect.ValueOf(parsed).Convert(toType).Interface(), true, nil
}
