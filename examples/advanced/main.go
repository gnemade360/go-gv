package main

import (
	"fmt"
	"reflect"

	"github.com/gnemade360/go-gv/pkg/converter"
	"github.com/gnemade360/go-gv/pkg/gv"
)

func main() {
	fmt.Println("=== Advanced go-gv Examples ===")
	fmt.Println()

	specificTypeConversion()
	customTypeInferencer()
	sliceHandling()
	interfaceUsage()
	registryConversion()
	typeConstants()
}

func specificTypeConversion() {
	fmt.Println("1. Converting with specific type:")

	val := "3.14"
	v := gv.NewGVWithType(val, gv.Float64)

	fmt.Printf("   Input: %v\n", val)
	fmt.Printf("   Type: %v\n", v.Type())
	fmt.Printf("   Float64: %f\n", v.Float64())
	fmt.Printf("   Int64: %d\n", v.Int64())
	fmt.Println()
}

func customTypeInferencer() {
	fmt.Println("2. Using Type Inferer:")

	num := 42

	inferers := []gv.TypeInferer{&gv.TypeInferer64{}}
	v, err := gv.NewGVWithTypeInferer(num, inferers)

	if err == nil {
		fmt.Printf("   Input: %v\n", num)
		fmt.Printf("   Inferred type: %v\n", v.Type())
		fmt.Printf("   Int64: %d\n", v.Int64())
	}
	fmt.Println()
}

func sliceHandling() {
	fmt.Println("3. Slice handling:")

	data := []string{"one", "two", "three"}

	v := gv.NewGV(data)

	if v.Slice() != nil {
		fmt.Printf("   Original slice: %v\n", data)
		fmt.Printf("   Number of GV values: %d\n", len(v.Slice()))
		fmt.Println("   Values:")
		for i, gvItem := range v.Slice() {
			fmt.Printf("     [%d] %s\n", i, gvItem.String())
		}
	}
	fmt.Println()
}

func interfaceUsage() {
	fmt.Println("4. Using IGV interface:")

	var igv gv.IGV = &gv.GV{}

	val := "100"

	igv.SetValue(val)

	fmt.Printf("   Set value: %s\n", val)
	fmt.Printf("   Type: %v\n", igv.GetType())

	if concrete, ok := igv.(*gv.GV); ok {
		fmt.Printf("   Int: %d\n", concrete.Int())
		fmt.Printf("   String: %s\n", concrete.String())
	}
	fmt.Println()
}

func registryConversion() {
	fmt.Println("5. Direct registry conversion:")

	data := map[string]interface{}{
		"count":  "42",
		"active": true,
		"rate":   3.14,
	}

	for key, value := range data {
		i := converter.To[int](value)
		s := converter.To[string](value)
		fmt.Printf("   %s: %v -> int: %d, string: %q\n", key, value, i, s)
	}
	fmt.Println()
}

func typeConstants() {
	fmt.Println("6. Using type constants:")

	types := []reflect.Type{
		gv.Bool,
		gv.Int,
		gv.Int32,
		gv.Int64,
		gv.Float32,
		gv.Float64,
		gv.String,
	}

	fmt.Println("   Available type constants:")
	for _, t := range types {
		fmt.Printf("     - %v\n", t)
	}
	fmt.Println()
}
