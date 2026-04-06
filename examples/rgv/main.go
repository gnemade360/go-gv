package main

import (
	"fmt"
	"reflect"

	"github.com/gnemade360/go-gv/pkg/converter"
)

func main() {
	fmt.Println("=== Converter Examples ===")
	fmt.Println()

	basicConversion()
	errorHandling()
	genericToFunction()
	customConverter()
}

func basicConversion() {
	fmt.Println("1. Basic Conversion:")

	gv := converter.New("42")
	fmt.Printf("   converter.New(\"42\"):\n")
	fmt.Printf("     .Int()     = %d\n", gv.Int())
	fmt.Printf("     .Float64() = %f\n", gv.Float64())
	fmt.Printf("     .String()  = %q\n\n", gv.String())

	gv2 := converter.New(3.14)
	fmt.Printf("   converter.New(3.14):\n")
	fmt.Printf("     .Int()     = %d\n", gv2.Int())
	fmt.Printf("     .String()  = %q\n\n", gv2.String())
}

func errorHandling() {
	fmt.Println("2. Error Handling:")

	gv := converter.New("not-a-number")

	val, err := gv.IntE()
	if err != nil {
		fmt.Printf("   IntE() error: %v\n", err)
	} else {
		fmt.Printf("   IntE() = %d\n", val)
	}

	val2 := gv.Int()
	fmt.Printf("   Int() (no error) = %d\n\n", val2)
}

func genericToFunction() {
	fmt.Println("3. Generic To[T] and ToE[T] Functions:")

	i := converter.To[int]("123")
	fmt.Printf("   To[int](\"123\") = %d\n", i)

	s := converter.To[string](456)
	fmt.Printf("   To[string](456) = %q\n", s)

	f, err := converter.ToE[float64]("3.14")
	fmt.Printf("   ToE[float64](\"3.14\") = %f, err: %v\n", f, err)

	b, err := converter.ToE[bool]("true")
	fmt.Printf("   ToE[bool](\"true\") = %v, err: %v\n", b, err)

	invalid := converter.To[int]("not-a-number")
	fmt.Printf("   To[int](\"not-a-number\") = %d (zero value on error)\n\n", invalid)
}

type UserID int64

func customConverter() {
	fmt.Println("4. Custom Converter Registration:")

	registry := converter.NewRegistry()

	registry.Register(
		reflect.TypeOf(""),
		reflect.TypeOf(UserID(0)),
		func(from any) (any, error) {
			s := from.(string)
			if len(s) > 0 && s[0] == 'U' {
				s = s[1:]
			}
			i, err := converter.ToE[int64](s)
			if err != nil {
				return nil, err
			}
			return UserID(i), nil
		},
	)

	gv := converter.NewWithRegistry("U12345", registry)

	result, err := gv.To(reflect.TypeOf(UserID(0)))
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
	} else {
		fmt.Printf("   \"U12345\" -> UserID = %v\n\n", result)
	}
}
