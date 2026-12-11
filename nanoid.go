// Package nanoid generates cryptographically random string identifiers.
package nanoid

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math"
	"math/bits"
	"strings"
	"unicode/utf8"
)

const (
	Alphabet    = "_-0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	DefaultSize = 21
)

// New generates an ID using Alphabet and DefaultSize.
func New() (string, error) {
	return Generate(Alphabet, DefaultSize)
}

// Generate generates an ID of size Unicode characters using alphabet.
// The alphabet must contain between 1 and 256 characters.
func Generate(alphabet string, size int) (string, error) {
	return generate(rand.Reader, alphabet, size)
}

func generate(random io.Reader, alphabet string, size int) (string, error) {
	if !utf8.ValidString(alphabet) {
		return "", errors.New("alphabet must be valid UTF-8")
	}
	letters := []rune(alphabet)
	if len(letters) == 0 || len(letters) > 256 {
		return "", errors.New("alphabet must contain between 1 and 256 characters")
	}
	if size < 1 {
		return "", errors.New("size must be greater than 0")
	}
	if len(letters) == 1 {
		return strings.Repeat(string(letters[0]), size), nil
	}

	mask := (1 << bits.Len(uint(len(letters)-1))) - 1
	// Bound the buffer size; large IDs can consume multiple batches.
	batchSize := min(size, 4096)
	step := int(math.Ceil(1.6 * float64(mask) * float64(batchSize) / float64(len(letters))))
	buffer := make([]byte, step)
	id := make([]rune, 0, size)
	for len(id) < size {
		if _, err := io.ReadFull(random, buffer); err != nil {
			return "", fmt.Errorf("read random bytes: %w", err)
		}
		for _, value := range buffer {
			index := int(value) & mask
			if index >= len(letters) {
				continue
			}
			id = append(id, letters[index])
			if len(id) == size {
				break
			}
		}
	}
	return string(id), nil
}
