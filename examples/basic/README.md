# Basic go-gv Examples

This example demonstrates the most common use cases for go-gv.

## What This Example Shows

1. **String to Types**: Converting a string to various numeric types
2. **Number to Types**: Converting numbers to different representations
3. **Boolean to Types**: How booleans are converted
4. **Map Handling**: Working with maps through go-gv

## Running

```bash
go run main.go
```

## Key Concepts

### Read-Favored Design

Notice how values are accessed directly from fields like `ValInt64`, `ValString`, etc. This is the core benefit of go-gv - conversion happens once during creation, reads are just field access:

```go
v := gv.NewGV(&val)
fmt.Println(v.ValInt)     // Direct field access - O(1)
fmt.Println(v.ValFloat64) // Another field - also O(1)
```

### Automatic Conversion

The library automatically converts values to all common types:

```go
val := "42"
v := gv.NewGV(&val)
// Now v.ValInt = 42, v.ValFloat64 = 42.0, v.ValString = "42"
```

## Next Steps

- Check out `../typeconverter` to learn about the underlying conversion system
- See `../advanced` for more complex patterns like type inference and slice handling
