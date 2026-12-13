# go-nanoid

A Go library that makes random IDs with `crypto/rand`.
Each character is picked at random from the alphabet, with an equal chance for each one.
With the alphabet `ABC`, a 3-character ID could be `BAC` or even `AAA`.

Requires Go 1.24.0 or later.

```go
package main

import (
	"fmt"
	"log"

	nanoid "github.com/learies/go-nanoid"
)

func main() {
	id, err := nanoid.New()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(id)

	gen, err := nanoid.NewGenerator("0123456789abcdef")
	if err != nil {
		log.Fatal(err)
	}
	id, err = gen.Generate(16)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(id)
}
```

`New()` uses the alphabet `_-0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ` and a length of 21. `NewGenerator(alphabet)` checks a UTF-8 alphabet of 1 to 256 unique characters once; `Generate(size)` then makes IDs of 1 to 4096 Unicode characters. `Generate(alphabet, size)` does the same check on every call. A repeated character is an error. IDs can still collide.

## Compared with UUID v4

| | `New()` | UUID v4 |
|---|---|---|
| Length | 21 characters | 36 characters |
| Random bits | 126 | 122 |
| Alphabet | `A–Z`, `a–z`, `0–9`, `_`, `-` | `0–9`, `a–f`, and hyphens |

The default alphabet has 64 characters, so each one carries 6 bits. UUID v4 uses 6 of its 128 bits for the version and variant. The 126 bits count only when letter case is kept.

## Benchmarks

On an Apple M1 Pro running macOS (arm64) with Go 1.27.5, both libraries took
about the same time to generate a string. NanoID allocated 16 fewer bytes per ID.

| Function | Result | ns/op | B/op | allocs/op |
|---|---|---:|---:|---:|
| `nanoid.New()` | 21-character string | 291.1 | 48 | 2 |
| `uuid.NewString()` | 36-character string | 297.6 | 64 | 2 |
| `uuid.New()` | 16-byte UUID | 265.9 | 16 | 1 |

The table shows median results from 12 runs for each string function and 6 runs
for the binary UUID. The UUID v4 benchmarks used `github.com/google/uuid` v1.6.0
with its default settings. Results may vary by hardware and operating system.

Run tests with `go test ./...`.
