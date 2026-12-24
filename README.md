# bitsets

[![PkgGoDev](https://pkg.go.dev/badge/github.com/mdelah/bitset?tab=doc)](https://pkg.go.dev/github.com/mdelah/bitsets?tab=doc)
[![GoReportCard](https://goreportcard.com/badge/github.com/mdelah/bitsets)](https://goreportcard.com/report/github.com/mdelah/bitsets)

### Description

This small package provides bitset types for Go, leaning on `math/bits` under the hood. Example use cases might be
marking certain indices of a small slice, or keeping a selection of values from an enumeration.

There are a few similar other packages out there, this particular one has the following feature set:

- Friendly to stack allocation, zero value is good to go
- Separate types for fixed-width versions of capacity 8, 16, 32, 64, 128, 256 (`bit8` through `bit256`), 1024, 2048, and 8192 (`kbit`, `kbit2`, and `kbit8`), plus a variable-width one (`vbit`)
- Fluent methods for usual logic operations (`Not`, `And`, `Or`, etc), each with a self-assigning version (`AssignNot`, `AssignAnd`, `AssignOr`, etc)
- Loop over the values (or contiguous sub-ranges) with range-func
- The self-assigning operations on the widest types (`kbit2` and up) use the standard library's `simd` package when built with Go 1.28 or later on amd64
- No dependencies

The various types provide a similar interface, so you can swap between with relative ease if needs change.

### License

MIT
