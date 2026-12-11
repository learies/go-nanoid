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
	// Alphabet is the default set of characters.
	Alphabet = "_-0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	// DefaultSize is the length of an ID from New.
	DefaultSize = 21
	// MaxSize is the longest ID Generate will make.
	MaxSize = 4096
)

// New generates an ID using Alphabet and DefaultSize.
func New() (string, error) {
	return Generate(Alphabet, DefaultSize)
}

// Generate generates an ID of size Unicode characters using alphabet.
// The alphabet must contain between 1 and 256 unique characters.
// Size must be between 1 and MaxSize.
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
	// A repeated character would be chosen more often than the others.
	seen := make(map[rune]struct{}, len(letters))
	for _, letter := range letters {
		if _, ok := seen[letter]; ok {
			return "", errors.New("alphabet contains duplicate characters")
		}
		seen[letter] = struct{}{}
	}
	if size < 1 || size > MaxSize {
		return "", fmt.Errorf("size must be between 1 and %d", MaxSize)
	}
	// One character has only one possible ID, so skip random bytes.
	if len(letters) == 1 {
		return strings.Repeat(string(letters[0]), size), nil
	}

	// The mask is one less than a power of two. Indexes past the alphabet are
	// skipped, so each character stays equally likely.
	mask := (1 << bits.Len(uint(len(letters)-1))) - 1
	// Some bytes are skipped, so read more than the ID needs. Read again if that
	// is not enough.
	step := int(math.Ceil(1.6 * float64(mask) * float64(size) / float64(len(letters))))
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
