# go-nanoid

A Go library that makes random IDs with `crypto/rand`.
Bytes outside the alphabet are skipped, so each character is equally likely.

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

	id, err = nanoid.Generate("0123456789abcdef", 16)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(id)
}
```

`New()` uses the alphabet `_-0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ` and a length of 21. `Generate(alphabet, size)` takes a UTF-8 alphabet of 1 to 256 unique characters and a length of 1 to 4096 Unicode characters. A repeated character is an error. IDs can still collide.

Run tests with `go test ./...`.
