# Advanced go-gv Examples

This example demonstrates advanced features and patterns for power users.

## What This Example Shows

1. **Specific Type Conversion**: Using `NewGVWithType` to specify target type
2. **Type Inference**: Custom type inference with `TypeInferer`
3. **Slice Handling**: Converting slices to collections of GV
4. **Interface Usage**: Working with the `IGV` interface

## Running

```bash
go run main.go
```

## Key Concepts

### Type Hints

Sometimes you want to force a specific type interpretation:

```go
val := interface{}("3.14")
v := gv.NewGVWithType(&val, gv.Float64)
// v.Type is now Float64 specifically
```

### Custom Type Inference

Type inferencers allow you to customize how types are determined:

```go
// TypeInferer64 normalizes integer types to int64
inferers := []gv.TypeInferer{&gv.TypeInferer64{}}
v, _ := gv.NewGVWithTypeInferer(&val, inferers)
```

Built-in inferencers:
- `TypeInferer32`: Normalizes ints to int32
- `TypeInferer64`: Normalizes ints to int64, floats to float64

### Slice Handling

go-gv can convert slices to collections of GV values:

```go
data := []string{"one", "two", "three"}
v := gv.NewGV(&data)
// v.Values is now []*GV with each string converted
```

### Interface-Based Design

The `IGV` interface allows for flexible usage:

```go
var igv gv.IGV = &gv.GV{}
igv.SetValue(&val)
igv.SetTypeConverter(&gv.SedulousTypeConverter{})
```

## Use Cases

These advanced patterns are useful for:
- Building flag/config libraries with custom type handling
- Processing heterogeneous data (JSON, APIs)
- Creating type-safe wrappers around dynamic data
- Building validation/transformation pipelines

## Performance Considerations

- Type inference adds overhead during GV creation
- Slice handling creates one GV per element
- Consider using the TypeConverter directly for single conversions

## Next Steps

- Review the source code in `../../gv.go` to understand implementation
- Check test files (`../../*_test.go`) for more usage patterns
