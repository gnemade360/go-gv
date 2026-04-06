package converter

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

type UserID int64
type Email string
type Money struct {
	Amount   int64
	Currency string
}

func TestBasicTo(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected any
	}{
		{"string to int", "42", 42},
		{"string to int64", "123", int64(123)},
		{"string to float64", "3.14", 3.14},
		{"int to string", 123, "123"},
		{"float to string", 3.14, "3.14"},
		{"bool to string", true, "true"},
		{"string to bool", "true", true},
		{"int to bool", 1, true},
		{"int to bool zero", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			switch expected := tt.expected.(type) {
			case int:
				got := To[int](tt.input)
				if got != expected {
					t.Errorf("To[int](%v) = %v, want %v", tt.input, got, expected)
				}
			case int64:
				got := To[int64](tt.input)
				if got != expected {
					t.Errorf("To[int64](%v) = %v, want %v", tt.input, got, expected)
				}
			case float64:
				got := To[float64](tt.input)
				if got != expected {
					t.Errorf("To[float64](%v) = %v, want %v", tt.input, got, expected)
				}
			case string:
				got := To[string](tt.input)
				if got != expected {
					t.Errorf("To[string](%v) = %v, want %v", tt.input, got, expected)
				}
			case bool:
				got := To[bool](tt.input)
				if got != expected {
					t.Errorf("To[bool](%v) = %v, want %v", tt.input, got, expected)
				}
			}
		})
	}
}

func TestToE_Success(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected any
	}{
		{"string to int", "42", 42},
		{"string to float64", "3.14", 3.14},
		{"string to bool", "true", true},
		{"int to string", 456, "456"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			switch expected := tt.expected.(type) {
			case int:
				got, err := ToE[int](tt.input)
				if err != nil {
					t.Errorf("ToE[int](%v) error = %v", tt.input, err)
				}
				if got != expected {
					t.Errorf("ToE[int](%v) = %v, want %v", tt.input, got, expected)
				}
			case float64:
				got, err := ToE[float64](tt.input)
				if err != nil {
					t.Errorf("ToE[float64](%v) error = %v", tt.input, err)
				}
				if got != expected {
					t.Errorf("ToE[float64](%v) = %v, want %v", tt.input, got, expected)
				}
			case bool:
				got, err := ToE[bool](tt.input)
				if err != nil {
					t.Errorf("ToE[bool](%v) error = %v", tt.input, err)
				}
				if got != expected {
					t.Errorf("ToE[bool](%v) = %v, want %v", tt.input, got, expected)
				}
			case string:
				got, err := ToE[string](tt.input)
				if err != nil {
					t.Errorf("ToE[string](%v) error = %v", tt.input, err)
				}
				if got != expected {
					t.Errorf("ToE[string](%v) = %v, want %v", tt.input, got, expected)
				}
			}
		})
	}
}

func TestToE_Error(t *testing.T) {
	tests := []struct {
		name  string
		input any
	}{
		{"invalid string to int", "not-a-number"},
		{"invalid string to float", "abc"},
		{"invalid string to bool", "maybe"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			switch tt.name {
			case "invalid string to int":
				_, err := ToE[int](tt.input)
				if err == nil {
					t.Errorf("ToE[int](%v) expected error, got nil", tt.input)
				}
			case "invalid string to float":
				_, err := ToE[float64](tt.input)
				if err == nil {
					t.Errorf("ToE[float64](%v) expected error, got nil", tt.input)
				}
			case "invalid string to bool":
				_, err := ToE[bool](tt.input)
				if err == nil {
					t.Errorf("ToE[bool](%v) expected error, got nil", tt.input)
				}
			}
		})
	}
}

func TestMustTo_Success(t *testing.T) {
	got := MustTo[int]("42")
	if got != 42 {
		t.Errorf("MustTo[int](\"42\") = %v, want 42", got)
	}
}

func TestMustTo_Panic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("MustTo[int](\"invalid\") should panic")
		}
	}()
	MustTo[int]("invalid")
}

func TestCustomTypeRegistration(t *testing.T) {
	registry := NewRegistry()

	registry.Register(
		reflect.TypeOf(""),
		reflect.TypeOf(UserID(0)),
		func(from any) (any, error) {
			s := from.(string)
			if strings.HasPrefix(s, "user:") {
				s = s[5:]
			}
			id, err := ToE[int64](s)
			if err != nil {
				return nil, err
			}
			return UserID(id), nil
		},
	)

	conv := NewConverter(registry)

	tests := []struct {
		name     string
		input    string
		expected UserID
		wantErr  bool
	}{
		{"with prefix", "user:12345", UserID(12345), false},
		{"without prefix", "67890", UserID(67890), false},
		{"invalid", "user:abc", UserID(0), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := conv.Convert(tt.input, reflect.TypeOf(UserID(0)))
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error for input %q", tt.input)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			got := result.(UserID)
			if got != tt.expected {
				t.Errorf("Convert(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestRegisterFunc(t *testing.T) {
	registry := NewRegistry()

	registry.RegisterFunc("", Email(""), func(from any) (any, error) {
		s := from.(string)
		if !strings.Contains(s, "@") {
			return nil, fmt.Errorf("invalid email: missing @")
		}
		return Email(strings.ToLower(s)), nil
	})

	conv := NewConverter(registry)

	tests := []struct {
		name     string
		input    string
		expected Email
		wantErr  bool
	}{
		{"valid email", "Test@Example.COM", Email("test@example.com"), false},
		{"simple email", "user@domain.org", Email("user@domain.org"), false},
		{"invalid email", "invalid-email", Email(""), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := conv.Convert(tt.input, reflect.TypeOf(Email("")))
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error for input %q", tt.input)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			got := result.(Email)
			if got != tt.expected {
				t.Errorf("Convert(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestAddFallback(t *testing.T) {
	registry := NewRegistry()

	registry.AddFallback(func(from any, toType reflect.Type) (any, bool, error) {
		if toType != reflect.TypeOf(Money{}) {
			return nil, false, nil
		}

		s, ok := from.(string)
		if !ok {
			return nil, false, nil
		}

		if strings.HasPrefix(s, "$") {
			amount, err := ToE[int64](s[1:])
			if err != nil {
				return nil, true, err
			}
			return Money{Amount: amount * 100, Currency: "USD"}, true, nil
		}

		if strings.HasSuffix(s, " EUR") {
			amount, err := ToE[int64](strings.TrimSuffix(s, " EUR"))
			if err != nil {
				return nil, true, err
			}
			return Money{Amount: amount * 100, Currency: "EUR"}, true, nil
		}

		return nil, false, nil
	})

	conv := NewConverter(registry)

	tests := []struct {
		name     string
		input    string
		expected Money
		wantErr  bool
	}{
		{"USD format", "$150", Money{Amount: 15000, Currency: "USD"}, false},
		{"EUR format", "200 EUR", Money{Amount: 20000, Currency: "EUR"}, false},
		{"invalid USD", "$abc", Money{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := conv.Convert(tt.input, reflect.TypeOf(Money{}))
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error for input %q", tt.input)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			got := result.(Money)
			if got != tt.expected {
				t.Errorf("Convert(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestPrependFallback(t *testing.T) {
	registry := NewRegistry()

	callOrder := []string{}

	registry.AddFallback(func(from any, toType reflect.Type) (any, bool, error) {
		callOrder = append(callOrder, "first")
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
		t.Errorf("expected prepended fallback to be called first, got %v", callOrder)
	}
}

func TestNewRegistry(t *testing.T) {
	registry := NewRegistry()
	if registry == nil {
		t.Error("NewRegistry() returned nil")
	}

	conv := NewConverter(registry)
	result, err := conv.Convert("42", reflect.TypeOf(0))
	if err != nil {
		t.Errorf("new registry should have builtins: %v", err)
	}
	if result.(int) != 42 {
		t.Errorf("expected 42, got %v", result)
	}
}

func TestDefaultRegistry(t *testing.T) {
	registry := DefaultRegistry()
	if registry == nil {
		t.Error("DefaultRegistry() returned nil")
	}
}

func TestDefaultConverter(t *testing.T) {
	conv := DefaultConverter()
	if conv == nil {
		t.Error("DefaultConverter() returned nil")
	}

	result, err := conv.Convert("100", reflect.TypeOf(0))
	if err != nil {
		t.Errorf("default converter should work: %v", err)
	}
	if result.(int) != 100 {
		t.Errorf("expected 100, got %v", result)
	}
}

func TestConversionError(t *testing.T) {
	_, err := ToE[int]("invalid")
	if err == nil {
		t.Fatal("expected error")
	}

	convErr, ok := err.(*ConversionError)
	if !ok {
		t.Fatalf("expected *ConversionError, got %T", err)
	}

	if convErr.From == nil {
		t.Error("ConversionError.From should not be nil")
	}
	if convErr.To == nil {
		t.Error("ConversionError.To should not be nil")
	}

	errStr := convErr.Error()
	if errStr == "" {
		t.Error("ConversionError.Error() should not be empty")
	}
}

func TestUintConversions(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected uint64
	}{
		{"string to uint64", "42", uint64(42)},
		{"int to uint64", 100, uint64(100)},
		{"float to uint64", 3.9, uint64(3)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := To[uint64](tt.input)
			if got != tt.expected {
				t.Errorf("To[uint64](%v) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestSameTypeConversion(t *testing.T) {
	input := "hello"
	got := To[string](input)
	if got != input {
		t.Errorf("To[string](%q) = %q, want %q", input, got, input)
	}

	intInput := 42
	gotInt := To[int](intInput)
	if gotInt != intInput {
		t.Errorf("To[int](%d) = %d, want %d", intInput, gotInt, intInput)
	}
}

func TestNewConverter(t *testing.T) {
	registry := NewRegistry()
	conv := NewConverter(registry)
	if conv == nil {
		t.Error("NewConverter() returned nil")
	}
}

func TestConverterConvert(t *testing.T) {
	conv := DefaultConverter()

	result, err := conv.Convert("42", reflect.TypeOf(0))
	if err != nil {
		t.Errorf("Convert error: %v", err)
	}
	if result.(int) != 42 {
		t.Errorf("expected 42, got %v", result)
	}
}

func TestConverterConvertTo(t *testing.T) {
	conv := DefaultConverter()

	var result int
	err := conv.ConvertTo("42", &result)
	if err != nil {
		t.Errorf("ConvertTo error: %v", err)
	}
	if result != 42 {
		t.Errorf("expected 42, got %v", result)
	}
}

func TestConverterMustConvert(t *testing.T) {
	conv := DefaultConverter()

	result := conv.MustConvert("42", reflect.TypeOf(0))
	if result.(int) != 42 {
		t.Errorf("expected 42, got %v", result)
	}
}

func TestConverterMustConvert_Panic(t *testing.T) {
	conv := DefaultConverter()

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("MustConvert should panic on error")
		}
	}()

	conv.MustConvert("invalid", reflect.TypeOf(0))
}
