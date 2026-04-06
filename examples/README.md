# go-gv Examples

This directory contains working examples demonstrating various features of the go-gv library.

## Available Examples

### 1. Basic (`basic/`)

Simple, straightforward examples showing the most common use cases:
- Type conversion from strings, numbers, booleans
- Accessing pre-converted values
- Basic map handling

**Run:**
```bash
cd basic && go run main.go
```

### 2. TypeConverter (`typeconverter/`)

Examples focused on using the `SedulousTypeConverter` directly:
- Converting between all supported types
- Error handling with `*E` methods
- Safe vs unsafe conversion methods

**Run:**
```bash
cd typeconverter && go run main.go
```

### 3. Advanced (`advanced/`)

Advanced patterns and features:
- Using specific type hints with `NewGVWithType`
- Custom type inference with `TypeInferer`
- Slice/array handling
- Working with the `IGV` interface

**Run:**
```bash
cd advanced && go run main.go
```

## Running All Examples

From this directory:

```bash
for dir in */; do
  echo "Running $dir..."
  (cd "$dir" && go run main.go)
  echo ""
done
```

## Modifying Examples

Each example is a standalone Go module with its own `go.mod` file. The `replace` directive points to the parent library, so changes to the main library are immediately reflected when running examples.

Feel free to modify these examples to experiment with the library!
