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
	// MaxSize is the longest ID this package will make.
	MaxSize = 4096
	// One random byte can select at most 256 different characters.
	maxAlphabetLen = 256
)

var (
	errAlphabetSize = errors.New("alphabet must contain between 1 and 256 characters")
	errDuplicate    = errors.New("alphabet contains duplicate characters")
)

// Generator produces IDs for one alphabet.
// Create one with NewGenerator. Calling Generate on the zero value returns an error.
// Multiple goroutines can use the same Generator at the same time.
type Generator struct {
	// letters is an ASCII alphabet. Indexes are raw bytes.
	letters string
	// runes is a non-ASCII alphabet.
	runes []rune
	// mask keeps the low bits of a random byte. It is one less than a power of two.
	mask int
	// single is set when the alphabet has one character.
	// That alphabet has only one possible ID, so generation skips random bytes.
	single string
}

// Check the default alphabet once so New can reuse it on every call.
var defaultGenerator = mustGenerator(Alphabet)

// mustGenerator creates the default generator and panics if the alphabet is invalid.
func mustGenerator(alphabet string) Generator {
	g, err := NewGenerator(alphabet)
	if err != nil {
		panic(err)
	}
	return g
}

// New generates an ID using Alphabet and DefaultSize.
func New() (string, error) {
	return defaultGenerator.generate(rand.Reader, DefaultSize)
}

// Generate returns an ID with size runes (Unicode code points) from alphabet.
// The alphabet must contain between 1 and 256 unique characters.
// Size must be between 1 and MaxSize.
// Generate checks custom alphabets on every call. To reuse one, use NewGenerator.
func Generate(alphabet string, size int) (string, error) {
	return generate(rand.Reader, alphabet, size)
}

// NewGenerator checks alphabet once and returns a Generator for it.
// The alphabet must be valid UTF-8 and contain between 1 and 256 unique characters.
// With a single character, every ID of the same size is identical.
func NewGenerator(alphabet string) (Generator, error) {
	// A rune uses at most four UTF-8 bytes. Reject longer input before making a rune slice.
	if len(alphabet) == 0 || len(alphabet) > maxAlphabetLen*utf8.UTFMax {
		return Generator{}, errAlphabetSize
	}
	// A valid ASCII alphabet can contain at most 128 distinct bytes.
	if len(alphabet) <= utf8.RuneSelf && isASCII(alphabet) {
		// Each ASCII byte can index the table directly, so we can skip the map.
		var seen [utf8.RuneSelf]bool
		for i := 0; i < len(alphabet); i++ {
			letter := alphabet[i]
			if seen[letter] {
				return Generator{}, errDuplicate
			}
			seen[letter] = true
		}
		if len(alphabet) == 1 {
			return Generator{single: alphabet}, nil
		}
		return Generator{letters: alphabet, mask: indexMask(len(alphabet))}, nil
	}

	if !utf8.ValidString(alphabet) {
		return Generator{}, errors.New("alphabet must be valid UTF-8")
	}
	letters := []rune(alphabet)
	if len(letters) > maxAlphabetLen {
		return Generator{}, errAlphabetSize
	}
	// A repeated character would be chosen more often than the others.
	seen := make(map[rune]struct{}, len(letters))
	for _, letter := range letters {
		if _, ok := seen[letter]; ok {
			return Generator{}, errDuplicate
		}
		seen[letter] = struct{}{}
	}
	if len(letters) == 1 {
		return Generator{single: string(letters[0])}, nil
	}
	return Generator{runes: letters, mask: indexMask(len(letters))}, nil
}

// isASCII reports whether every byte in s is below 128.
func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// indexMask keeps just enough bits to represent the largest valid index.
// For five letters, the mask is 7. We skip indices 5 to 7 to keep the odds equal.
func indexMask(n int) int {
	return (1 << bits.Len(uint(n-1))) - 1
}

// Generate returns an ID with size runes from the generator's alphabet.
// Size must be between 1 and MaxSize.
func (g Generator) Generate(size int) (string, error) {
	return g.generate(rand.Reader, size)
}

// generate checks the generator and size, then picks how to build the ID.
func (g Generator) generate(random io.Reader, size int) (string, error) {
	if g.single == "" && g.letters == "" && len(g.runes) == 0 {
		return "", errors.New("generator is uninitialized")
	}
	if size < 1 || size > MaxSize {
		return "", fmt.Errorf("size must be between 1 and %d", MaxSize)
	}
	if g.single != "" {
		return strings.Repeat(g.single, size), nil
	}
	if g.letters != "" {
		return g.generateASCII(random, size)
	}
	return g.generateRunes(random, size)
}

// generateASCII uses each accepted index to look up one byte in the alphabet.
func (g Generator) generateASCII(random io.Reader, size int) (string, error) {
	// A power-of-two length makes every masked byte a valid index.
	if g.mask == len(g.letters)-1 {
		id := make([]byte, size)
		if err := readRandom(random, id); err != nil {
			return "", err
		}
		for i, b := range id {
			id[i] = g.letters[int(b)&g.mask]
		}
		return string(id), nil
	}

	step := batchSize(g.mask, size, len(g.letters))
	buffer := make([]byte, step)
	id := make([]byte, 0, size)
	for len(id) < size {
		if err := readRandom(random, buffer); err != nil {
			return "", err
		}
		for _, value := range buffer {
			index := int(value) & g.mask
			if index >= len(g.letters) {
				continue
			}
			id = append(id, g.letters[index])
			if len(id) == size {
				break
			}
		}
	}
	return string(id), nil
}

// generateRunes builds the ID one rune at a time because a rune can span several UTF-8 bytes.
func (g Generator) generateRunes(random io.Reader, size int) (string, error) {
	n := len(g.runes)
	if g.mask == n-1 {
		raw := make([]byte, size)
		if err := readRandom(random, raw); err != nil {
			return "", err
		}
		id := make([]rune, size)
		for i, value := range raw {
			id[i] = g.runes[int(value)&g.mask]
		}
		return string(id), nil
	}

	step := batchSize(g.mask, size, n)
	buffer := make([]byte, step)
	id := make([]rune, 0, size)
	for len(id) < size {
		if err := readRandom(random, buffer); err != nil {
			return "", err
		}
		for _, value := range buffer {
			index := int(value) & g.mask
			if index >= n {
				continue
			}
			id = append(id, g.runes[index])
			if len(id) == size {
				break
			}
		}
	}
	return string(id), nil
}

// batchSize estimates how many random bytes to read when some indices are skipped.
// The factor 1.6 reduces the chance of needing another read.
func batchSize(mask, size, alphabetLen int) int {
	return int(math.Ceil(1.6 * float64(mask) * float64(size) / float64(alphabetLen)))
}

// readRandom fills the entire buffer or returns an error.
func readRandom(random io.Reader, buf []byte) error {
	if _, err := io.ReadFull(random, buf); err != nil {
		return fmt.Errorf("read random bytes: %w", err)
	}
	return nil
}

// generate reuses the default generator or creates one for a custom alphabet.
// Tests can pass a reader with known bytes to check the exact ID.
func generate(random io.Reader, alphabet string, size int) (string, error) {
	var (
		g   Generator
		err error
	)
	if alphabet == Alphabet {
		g = defaultGenerator
	} else {
		g, err = NewGenerator(alphabet)
		if err != nil {
			return "", err
		}
	}
	return g.generate(random, size)
}
