package main

import (
	"fmt"

	"github.com/gnemade360/go-gv/pkg/gv"
)

func main() {
	fmt.Println("=== Functional Options Pattern Examples ===")
	fmt.Println()

	basicUsage()
	withTypeOption()
	withTypeInfererOption()
	withEagerModeOption()
	multipleOptions()
}

func basicUsage() {
	fmt.Println("1. Basic usage (no options):")

	v := gv.NewGV("42")

	fmt.Printf("   Input: \"42\"\n")
	fmt.Printf("   Int: %d\n", v.Int())
	fmt.Printf("   Float64: %f\n", v.Float64())
	fmt.Printf("   String: %s\n", v.String())
	fmt.Println()
}

func withTypeOption() {
	fmt.Println("2. With WithType option:")

	v := gv.NewGV("3.14", gv.WithType(gv.Float64))

	fmt.Printf("   Input: \"3.14\"\n")
	fmt.Printf("   Type: %v\n", v.Type())
	fmt.Printf("   Float64: %f\n", v.Float64())
	fmt.Printf("   Int64: %d (truncated)\n", v.Int64())
	fmt.Println()
}

func withTypeInfererOption() {
	fmt.Println("3. With WithTypeInferer option:")

	v := gv.NewGV(42, gv.WithTypeInferer(&gv.TypeInferer64{}))

	fmt.Printf("   Input: 42 (int)\n")
	fmt.Printf("   Inferred type: %v\n", v.Type())
	fmt.Printf("   Int64: %d\n", v.Int64())
	fmt.Println()

	v2 := gv.NewGV(float32(3.14), gv.WithTypeInferer(&gv.TypeInferer64{}))

	fmt.Printf("   Input: 3.14 (float32)\n")
	fmt.Printf("   Inferred type: %v\n", v2.Type())
	fmt.Printf("   Float64: %f\n", v2.Float64())
	fmt.Println()
}

func withEagerModeOption() {
	fmt.Println("4. With WithEagerMode option:")

	v := gv.NewGV("100", gv.WithEagerMode(true))

	fmt.Printf("   Input: \"100\"\n")
	fmt.Printf("   Int: %d (precomputed)\n", v.Int())
	fmt.Printf("   Bool: %v (non-zero = true)\n", v.Bool())
	fmt.Println()
}

func multipleOptions() {
	fmt.Println("5. Combining multiple options:")

	v := gv.NewGV("200",
		gv.WithType(gv.Int64),
		gv.WithEagerMode(true),
	)

	fmt.Printf("   Input: \"200\"\n")
	fmt.Printf("   Type: %v\n", v.Type())
	fmt.Printf("   Int64: %d\n", v.Int64())
	fmt.Printf("   Float64: %f\n", v.Float64())
	fmt.Printf("   String: %s\n", v.String())
	fmt.Println()
}
