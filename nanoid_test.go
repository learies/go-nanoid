package nanoid

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNew(t *testing.T) {
	id, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if len(id) != DefaultSize || strings.Trim(id, Alphabet) != "" {
		t.Fatalf("invalid default ID: %q", id)
	}
}

func TestGenerate(t *testing.T) {
	for _, alphabet := range []string{"x", "abc", "аб🙂", string256()} {
		id, err := Generate(alphabet, 100)
		if err != nil {
			t.Fatal(err)
		}
		if utf8.RuneCountInString(id) != 100 || strings.Trim(id, alphabet) != "" {
			t.Fatalf("invalid ID for %q: %q", alphabet, id)
		}
	}
}

func string256() string {
	letters := make([]rune, 256)
	for i := range letters {
		letters[i] = rune(i)
	}
	return string(letters)
}

func TestInvalidArguments(t *testing.T) {
	for _, tc := range []struct {
		alphabet string
		size     int
	}{{"", 1}, {"abc", 0}, {"abc", -1}, {"abc", MaxSize + 1}, {string256() + "🙂", 1}, {"\xff", 1}, {"aa", 1}, {"aba", 1}, {"🙂🙂", 1}} {
		if _, err := Generate(tc.alphabet, tc.size); err == nil {
			t.Errorf("expected error for alphabet %q and size %d", tc.alphabet, tc.size)
		}
	}
}

func TestMaxSize(t *testing.T) {
	id, err := Generate("abc", MaxSize)
	if err != nil {
		t.Fatal(err)
	}
	if utf8.RuneCountInString(id) != MaxSize || strings.Trim(id, "abc") != "" {
		t.Fatalf("invalid max ID: length %d, %q", utf8.RuneCountInString(id), id)
	}
}

func TestSingleCharacterAlphabet(t *testing.T) {
	// A one-character alphabet does not read random bytes.
	id, err := generate(bytes.NewReader(nil), "🙂", 3)
	if err != nil || id != "🙂🙂🙂" {
		t.Fatalf("got %q, %v; want 🙂🙂🙂", id, err)
	}
}

func TestRejectOutOfRangeIndices(t *testing.T) {
	// Mask 3 rejects byte 3; the next batch supplies the last valid index.
	id, err := generate(bytes.NewReader([]byte{3, 0, 3, 1, 3, 2, 0, 0, 0, 0}), "abc", 3)
	if err != nil || id != "abc" {
		t.Fatalf("got %q, %v; want abc", id, err)
	}
}

func TestRandomReadError(t *testing.T) {
	if _, err := generate(bytes.NewReader(nil), "abc", 1); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}
