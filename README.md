# go-gv - Generic Value Type Converter for Go

A standalone Go library for handling values of different types with intelligent type conversion.

## Overview

`go-gv` provides a read-favored approach to handling values of different types. Instead of storing values as `interface{}` and converting on every access, it pre-converts and stores values in typed fields for fast access.

## Features

- ✅ **Pre-converted typed storage** - Values converted once, read many times
- ✅ **Intelligent type conversion** - Automatically converts between compatible types
- ✅ **Interface-based design** - Work with `IGV` interface for flexibility
- ✅ **Zero dependencies** - Pure Go, no external dependencies (except tests)
- ✅ **Comprehensive converter** - `SedulousTypeConverter` handles all common types

## Installation

```bash
go get github.com/gnemade360/go-gv
```

## Quick Start

```go
import gv "github.com/gnemade360/go-gv"

// Create a generic value
val := "123"
genericVal := gv.NewGV(&val)

// Access pre-converted values
fmt.Println(genericVal.ValInt64)    // 123 (converted from string)
fmt.Println(genericVal.ValString)   // "123"
fmt.Println(genericVal.ValFloat64)  // 123.0 (converted from string)
```

## Core Types

### GV (Generic Value)

The main struct that holds pre-converted values in typed fields:

```go
type GV struct {
    ValBool       bool
    ValString     string
    ValFloat32    float32
    ValFloat64    float64
    ValInt64      int64
    ValInt32      int32
    ValInt        int
    ValInt8       int8
    ValMap        *map[string]interface{}
    Value         *interface{}
    Values        []*GV
    Type          reflect.Type
    TypeConverter TypeConverter
    TypeInferers  []TypeInferer
}
```

### TypeConverter Interface

Handles intelligent cross-type conversions:

```go
type TypeConverter interface {
    ConvertToBool(interface{}) bool
    ConvertToBoolE(interface{}) (bool, error)
    ConvertToInt(interface{}) int
    ConvertToIntE(interface{}) (int, error)
    ConvertToInt32(interface{}) int32
    ConvertToInt32E(interface{}) (int32, error)
    ConvertToInt64(interface{}) int64
    ConvertToInt64E(interface{}) (int64, error)
    ConvertToFloat32(interface{}) float32
    ConvertToFloat32E(interface{}) (float32, error)
    ConvertToFloat64(interface{}) float64
    ConvertToFloat64E(interface{}) (float64, error)
    ConvertToString(interface{}) string
    ConvertToStringE(interface{}) (string, error)
    // ... map conversions
}
```

## Usage Examples

### Basic Type Conversion

```go
// String to various types
val := "42"
gv := gv.NewGV(&val)

fmt.Println(gv.ValInt)      // 42
fmt.Println(gv.ValInt64)    // 42
fmt.Println(gv.ValFloat64)  // 42.0
fmt.Println(gv.ValString)   // "42"
```

### Working with Specific Types

```go
// Create with specific type
val := interface{}("3.14")
gv := gv.NewGVWithType(&val, gv.Float64)

fmt.Println(gv.ValFloat64)  // 3.14
fmt.Println(gv.Type)        // float64
```

### Using SedulousTypeConverter Directly

```go
converter := &gv.SedulousTypeConverter{}

// Convert string to int
i, err := converter.ConvertToIntE("123")
// i = 123, err = nil

// Convert int to string
s, err := converter.ConvertToStringE(456)
// s = "456", err = nil

// Convert bool to int
num, err := converter.ConvertToIntE(true)
// num = 1, err = nil
```

## Type Constants

Pre-defined reflect.Type constants for common types:

```go
gv.Bool
gv.Int
gv.Int8
gv.Int16
gv.Int32
gv.Int64
gv.Uint
gv.Uint8
gv.Uint16
gv.Uint32
gv.Uint64
gv.Float32
gv.Float64
gv.String
```

## Use Cases

### Flag/Config Libraries

Perfect for flag parsing and configuration libraries that need to handle values from multiple sources with different types:

```go
type FlagValue struct {
    *gv.GV
    flagType FlagType
}

func (fv *FlagValue) String() string {
    return fv.ValString  // Direct field access!
}

func (fv *FlagValue) Int() int {
    return fv.ValInt  // No conversion needed
}
```

### API Response Handling

Handle dynamic API responses with varying types:

```go
response := map[string]interface{}{
    "count": "42",      // String from JSON
    "active": true,
    "rate": 3.14,
}

count := gv.NewGV(&response["count"])
// Access as any type: count.ValInt64, count.ValString, etc.
```

## Performance

- **Parse/Set**: O(1) conversion cost per value
- **Read**: O(1) direct field access (no conversion)
- **Memory**: ~96 bytes per GV instance

## Origin

Extracted and cleaned from `github.com/go-lib-enhancements/generic-value`, with:
- Removed SAP-specific dependencies
- Simplified package name (`gv` instead of `generic_value`)
- Pure Go implementation with zero external dependencies

## Project Structure

```
go-gv/
├── gv.go                    # Core GV type and functions
├── converter.go             # TypeConverter interface
├── converter_impl.go        # SedulousTypeConverter implementation
├── types.go                 # Type constants (Bool, Int, String, etc.)
├── utils.go                 # Utility functions
├── *_test.go               # Test files
├── examples/
│   ├── basic/              # Basic usage examples
│   ├── advanced/           # Advanced patterns and features
│   └── typeconverter/      # TypeConverter usage examples
├── go.mod
├── LICENSE
└── README.md
```

## Examples

This library includes several working examples to help you get started:

### Basic Examples

Simple usage patterns for common scenarios:

```bash
cd examples/basic
go run main.go
```

Demonstrates:
- String to various types conversion
- Number to various types conversion
- Boolean handling
- Map handling

### TypeConverter Examples

Direct usage of the `SedulousTypeConverter`:

```bash
cd examples/typeconverter
go run main.go
```

Demonstrates:
- Using converter methods with error handling
- Converting between all supported types
- Handling conversion errors

### Advanced Examples

Complex patterns and advanced features:

```bash
cd examples/advanced
go run main.go
```

Demonstrates:
- Specific type conversion with `NewGVWithType`
- Custom type inference
- Slice handling
- IGV interface usage
- Type constants

## Running Tests

```bash
go test -v
go test -cover
```

## Contributing

Contributions are welcome! Please ensure:
- All tests pass
- Code follows Go conventions
- New features include tests and examples

## License

MIT
