package main

import (
	"fmt"

	"github.com/gnemade360/go-gv/pkg/gv"
)

func main() {
	fmt.Println("=== Basic go-gv Examples ===\n")

	stringToTypes()
	numberToTypes()
	boolToTypes()
	sliceHandling()
}

func stringToTypes() {
	fmt.Println("1. String to various types:")
	val := "42"
	v := gv.NewGV(val)

	fmt.Printf("   Original: %q\n", val)
	fmt.Printf("   As int: %d\n", v.Int())
	fmt.Printf("   As int64: %d\n", v.Int64())
	fmt.Printf("   As float64: %f\n", v.Float64())
	fmt.Printf("   As string: %s\n\n", v.String())
}

func numberToTypes() {
	fmt.Println("2. Number to various types:")
	num := 3.14
	v := gv.NewGV(num)

	fmt.Printf("   Original: %v\n", num)
	fmt.Printf("   As float64: %f\n", v.Float64())
	fmt.Printf("   As int64: %d\n", v.Int64())
	fmt.Printf("   As string: %s\n\n", v.String())
}

func boolToTypes() {
	fmt.Println("3. Boolean to various types:")
	b := true
	v := gv.NewGV(b)

	fmt.Printf("   Original: %v\n", b)
	fmt.Printf("   As bool: %v\n", v.Bool())
	fmt.Printf("   As int: %d\n", v.Int())
	fmt.Printf("   As string: %s\n\n", v.String())
}

func sliceHandling() {
	fmt.Println("4. Slice handling:")
	data := []string{"one", "two", "three"}

	v := gv.NewGV(data)

	if slice := v.Slice(); slice != nil {
		fmt.Printf("   Slice length: %d\n", len(slice))
		for i, item := range slice {
			fmt.Printf("   [%d] = %s\n", i, item.String())
		}
	}
	fmt.Println()
}
