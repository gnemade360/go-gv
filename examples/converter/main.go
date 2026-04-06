package main

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/gnemade360/go-gv/pkg/converter"
)

type UserID int64

type Email string

type Money struct {
	Amount   int64
	Currency string
}

func main() {
	fmt.Println("=== Converter Package Examples ===")
	fmt.Println()
	fmt.Println("SOLID Architecture:")
	fmt.Println("  - Registry: stores converters (Single Responsibility)")
	fmt.Println("  - Converter: performs conversions (Single Responsibility)")
	fmt.Println()

	basicUsage()
	registryAndConverterPattern()
	customTypeConverter()
	registerFuncExample()
	fallbackExample()
}

func basicUsage() {
	fmt.Println("1. Basic Converter Usage:")
	fmt.Println("   Using converter.To[T] and converter.ToE[T] with default converter")
	fmt.Println()

	i := converter.To[int]("42")
	fmt.Printf("   converter.To[int](\"42\") = %d\n", i)

	f := converter.To[float64]("3.14")
	fmt.Printf("   converter.To[float64](\"3.14\") = %f\n", f)

	s := converter.To[string](123)
	fmt.Printf("   converter.To[string](123) = %q\n", s)

	b, err := converter.ToE[bool]("true")
	fmt.Printf("   converter.ToE[bool](\"true\") = %v, err: %v\n", b, err)

	_, err = converter.ToE[int]("not-a-number")
	fmt.Printf("   converter.ToE[int](\"not-a-number\") err: %v\n", err)
	fmt.Println()
}

func registryAndConverterPattern() {
	fmt.Println("2. Registry and Converter Pattern (SOLID):")
	fmt.Println("   Step 1: Create Registry (storage)")
	fmt.Println("   Step 2: Register converters")
	fmt.Println("   Step 3: Create Converter from Registry")
	fmt.Println("   Step 4: Use Converter to convert values")
	fmt.Println()

	registry := converter.NewRegistry()

	registry.RegisterFunc("", UserID(0), func(from any) (any, error) {
		s := from.(string)
		id, err := converter.ToE[int64](s)
		if err != nil {
			return nil, err
		}
		return UserID(id), nil
	})

	conv := converter.NewConverter(registry)

	result, err := conv.Convert("12345", reflect.TypeOf(UserID(0)))
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
	} else {
		fmt.Printf("   conv.Convert(\"12345\", UserID) = %v (type: %T)\n", result, result)
	}
	fmt.Println()
}

func customTypeConverter() {
	fmt.Println("3. Custom Type Converter with Prefix Handling:")
	fmt.Println()

	registry := converter.NewRegistry()

	registry.Register(
		reflect.TypeOf(""),
		reflect.TypeOf(UserID(0)),
		func(from any) (any, error) {
			s := from.(string)
			if strings.HasPrefix(s, "user:") {
				s = s[5:]
			}
			id, err := converter.ToE[int64](s)
			if err != nil {
				return nil, err
			}
			return UserID(id), nil
		},
	)

	conv := converter.NewConverter(registry)

	result, err := conv.Convert("user:12345", reflect.TypeOf(UserID(0)))
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
	} else {
		fmt.Printf("   \"user:12345\" -> UserID = %v (type: %T)\n", result, result)
	}
	fmt.Println()
}

func registerFuncExample() {
	fmt.Println("4. RegisterFunc - Simpler Registration:")
	fmt.Println("   Use example values instead of reflect.TypeOf")
	fmt.Println()

	registry := converter.NewRegistry()

	registry.RegisterFunc("", Email(""), func(from any) (any, error) {
		s := from.(string)
		if !strings.Contains(s, "@") {
			return nil, fmt.Errorf("invalid email: missing @")
		}
		return Email(strings.ToLower(s)), nil
	})

	conv := converter.NewConverter(registry)

	result, err := conv.Convert("John.Doe@Example.COM", reflect.TypeOf(Email("")))
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
	} else {
		fmt.Printf("   \"John.Doe@Example.COM\" -> Email = %v\n", result)
	}

	_, err = conv.Convert("invalid-email", reflect.TypeOf(Email("")))
	fmt.Printf("   \"invalid-email\" -> Email error: %v\n", err)
	fmt.Println()
}

func fallbackExample() {
	fmt.Println("5. Fallback Registration:")
	fmt.Println("   Add pattern-based conversion fallback")
	fmt.Println()

	registry := converter.NewRegistry()

	registry.AddFallback(func(from any, toType reflect.Type) (any, bool, error) {
		if toType != reflect.TypeOf(Money{}) {
			return nil, false, nil
		}

		s, ok := from.(string)
		if !ok {
			return nil, false, nil
		}

		if strings.HasPrefix(s, "$") {
			amount, err := converter.ToE[int64](s[1:])
			if err != nil {
				return nil, true, err
			}
			return Money{Amount: amount * 100, Currency: "USD"}, true, nil
		}

		if strings.HasSuffix(s, " EUR") {
			amount, err := converter.ToE[int64](strings.TrimSuffix(s, " EUR"))
			if err != nil {
				return nil, true, err
			}
			return Money{Amount: amount * 100, Currency: "EUR"}, true, nil
		}

		return nil, false, nil
	})

	conv := converter.NewConverter(registry)

	result, err := conv.Convert("$150", reflect.TypeOf(Money{}))
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
	} else {
		m := result.(Money)
		fmt.Printf("   \"$150\" -> Money{Amount: %d, Currency: %q}\n", m.Amount, m.Currency)
	}

	result2, err := conv.Convert("200 EUR", reflect.TypeOf(Money{}))
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
	} else {
		m := result2.(Money)
		fmt.Printf("   \"200 EUR\" -> Money{Amount: %d, Currency: %q}\n", m.Amount, m.Currency)
	}
	fmt.Println()
}
