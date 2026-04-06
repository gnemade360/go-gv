package rgv

import (
	"reflect"
	"testing"
)

func TestNewRegistry(t *testing.T) {
	registry := NewRegistry()
	if registry == nil {
		t.Error("NewRegistry() returned nil")
	}
}

func TestNewConverter(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)
	if conv == nil {
		t.Error("NewConverter() returned nil")
	}
}

func TestConverterRegistry_Register(t *testing.T) {
	registry := NewRegistry()

	type CustomType struct {
		Value int
	}

	registry.Register(typeString, reflect.TypeOf(CustomType{}), func(from any) (any, error) {
		s := from.(string)
		return CustomType{Value: len(s)}, nil
	})

	conv := NewConverter(registry)
	result, err := conv.Convert("hello", reflect.TypeOf(CustomType{}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.(CustomType).Value != 5 {
		t.Errorf("got %v, want CustomType{Value: 5}", result)
	}
}

func TestConverterRegistry_RegisterFunc(t *testing.T) {
	registry := NewRegistry()

	type MyString string

	registry.RegisterFunc("", MyString(""), func(from any) (any, error) {
		s := from.(string)
		return MyString("prefix:" + s), nil
	})

	conv := NewConverter(registry)
	result, err := conv.Convert("test", reflect.TypeOf(MyString("")))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.(MyString) != "prefix:test" {
		t.Errorf("got %v, want prefix:test", result)
	}
}

func TestConverterRegistry_AddFallback(t *testing.T) {
	registry := NewRegistry()

	type Special struct {
		Data string
	}

	registry.AddFallback(func(from any, toType reflect.Type) (any, bool, error) {
		if toType != reflect.TypeOf(Special{}) {
			return nil, false, nil
		}
		s, ok := from.(string)
		if !ok {
			return nil, false, nil
		}
		return Special{Data: s}, true, nil
	})

	conv := NewConverter(registry)
	result, err := conv.Convert("hello", reflect.TypeOf(Special{}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.(Special).Data != "hello" {
		t.Errorf("got %v, want Special{Data: hello}", result)
	}
}

func TestConverterRegistry_PrependFallback(t *testing.T) {
	registry := NewRegistry()

	callOrder := []string{}

	registry.AddFallback(func(from any, toType reflect.Type) (any, bool, error) {
		callOrder = append(callOrder, "added")
		return nil, false, nil
	})

	registry.PrependFallback(func(from any, toType reflect.Type) (any, bool, error) {
		callOrder = append(callOrder, "prepended")
		return nil, false, nil
	})

	conv := NewConverter(registry)
	conv.Convert("test", reflect.TypeOf(struct{}{}))

	if len(callOrder) < 2 {
		t.Fatalf("expected at least 2 fallback calls, got %d", len(callOrder))
	}

	if callOrder[0] != "prepended" {
		t.Errorf("expected prepended fallback first, got %v", callOrder)
	}
}

func TestNewWithRegistry(t *testing.T) {
	registry := NewRegistry()

	type DoubleInt int

	registry.Register(typeString, reflect.TypeOf(DoubleInt(0)), func(from any) (any, error) {
		s := from.(string)
		var i int
		for _, c := range s {
			if c >= '0' && c <= '9' {
				i = i*10 + int(c-'0')
			}
		}
		return DoubleInt(i * 2), nil
	})

	gv := NewWithRegistry("21", registry)
	result, err := gv.To(reflect.TypeOf(DoubleInt(0)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.(DoubleInt) != 42 {
		t.Errorf("got %v, want 42", result)
	}
}

func TestNewWithConverter(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)

	gv := NewWithConverter("123", conv)
	if gv.String() != "123" {
		t.Errorf("got %q, want \"123\"", gv.String())
	}
	if gv.Int() != 123 {
		t.Errorf("got %d, want 123", gv.Int())
	}
}

func TestGV_Methods(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)
	gv := NewWithConverter("42", conv)

	if gv.Int() != 42 {
		t.Errorf("Int() = %d, want 42", gv.Int())
	}
	if gv.Int64() != 42 {
		t.Errorf("Int64() = %d, want 42", gv.Int64())
	}
	if gv.Float64() != 42.0 {
		t.Errorf("Float64() = %f, want 42.0", gv.Float64())
	}
	if gv.String() != "42" {
		t.Errorf("String() = %q, want \"42\"", gv.String())
	}
}

func TestGV_ErrorMethods(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)
	gv := NewWithConverter("not-a-number", conv)

	_, err := gv.IntE()
	if err == nil {
		t.Error("expected error for invalid int conversion")
	}

	val := gv.Int()
	if val != 0 {
		t.Errorf("Int() should return 0 on error, got %d", val)
	}
}

func TestTypeConverter_Convert(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)

	result, err := conv.Convert("42", typeInt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(int) != 42 {
		t.Errorf("got %v, want 42", result)
	}
}

func TestTypeConverter_ConvertTo(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)

	var result int
	err := conv.ConvertTo("42", &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 42 {
		t.Errorf("got %d, want 42", result)
	}
}

func TestTypeConverter_MustConvert(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)

	result := conv.MustConvert("42", typeInt)
	if result.(int) != 42 {
		t.Errorf("got %v, want 42", result)
	}
}

func TestTypeConverter_MustConvert_Panic(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("MustConvert should panic on error")
		}
	}()

	conv.MustConvert("invalid", typeInt)
}

func TestTypeConverter_NilConversion(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)

	_, err := conv.Convert(nil, typeInt)
	if err == nil {
		t.Error("expected error for nil conversion")
	}
}

func TestTypeConverter_SameTypeConversion(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)

	result, err := conv.Convert(42, typeInt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 42 {
		t.Errorf("got %v, want 42", result)
	}
}

func TestBuiltinConversions(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)

	tests := []struct {
		name     string
		input    any
		toType   reflect.Type
		expected any
		wantErr  bool
	}{
		{"string to int", "42", typeInt, 42, false},
		{"string to int64", "100", typeInt64, int64(100), false},
		{"string to float64", "3.14", typeFloat64, 3.14, false},
		{"string to bool", "true", typeBool, true, false},
		{"int to string", 42, typeString, "42", false},
		{"float to string", 3.14, typeString, "3.14", false},
		{"bool to string", true, typeString, "true", false},
		{"int to float64", 42, typeFloat64, float64(42), false},
		{"float64 to int", 3.14, typeInt, 3, false},
		{"bool to int", true, typeInt, 1, false},
		{"int to bool", 1, typeBool, true, false},
		{"zero to bool", 0, typeBool, false, false},
		{"invalid string to int", "abc", typeInt, nil, true},
		{"invalid string to bool", "notbool", typeBool, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := conv.Convert(tt.input, tt.toType)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if result != tt.expected {
				t.Errorf("got %v (%T), want %v (%T)", result, result, tt.expected, tt.expected)
			}
		})
	}
}

func TestNumericCrossConversion(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)

	tests := []struct {
		from     any
		toType   reflect.Type
		expected any
	}{
		{int8(10), typeInt64, int64(10)},
		{int64(100), typeInt8, int8(100)},
		{uint32(50), typeInt, 50},
		{float32(3.5), typeInt, 3},
		{int(42), typeFloat32, float32(42)},
	}

	for _, tt := range tests {
		result, err := conv.Convert(tt.from, tt.toType)
		if err != nil {
			t.Errorf("Convert(%v, %v) error: %v", tt.from, tt.toType, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("Convert(%v, %v) = %v, want %v", tt.from, tt.toType, result, tt.expected)
		}
	}
}
