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

func TestASCIIAlphabetBoundary(t *testing.T) {
	ascii := make([]byte, utf8.RuneSelf)
	for i := range ascii {
		ascii[i] = byte(i)
	}
	id, err := generate(bytes.NewReader(ascii), string(ascii), len(ascii))
	if err != nil || id != string(ascii) {
		t.Fatalf("full ASCII alphabet: got %q, %v", id, err)
	}
	if _, err := NewGenerator("\x7fa\x7f"); err == nil {
		t.Fatal("accepted a duplicate ASCII character")
	}
	id, err = generate(bytes.NewReader([]byte{0, 1}), "\x7f\u0080", 2)
	if err != nil || id != "\x7f\u0080" {
		t.Fatalf("mixed alphabet: got %q, %v", id, err)
	}
}

func TestAlphabetByteLimit(t *testing.T) {
	letters := make([]rune, 256)
	for i := range letters {
		letters[i] = 0x10000 + rune(i) // Each rune occupies four UTF-8 bytes.
	}
	alphabet := string(letters)
	if _, err := NewGenerator(alphabet); err != nil {
		t.Fatalf("1024-byte alphabet: %v", err)
	}
	if _, err := NewGenerator(alphabet + "a"); err == nil {
		t.Fatal("accepted a 1025-byte alphabet")
	}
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

func TestUnicodeIndices(t *testing.T) {
	for _, tc := range []struct {
		name, alphabet, want string
		input                []byte
	}{
		{"power of two", "я界🙂é", "éя🙂界", []byte{255, 4, 6, 1}},
		// Masked index 3 is rejected; the final rune comes from the next batch.
		{"with rejection", "я界🙂", "🙂я界", []byte{3, 6, 7, 4, 255, 5, 0, 0, 0, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id, err := generate(bytes.NewReader(tc.input), tc.alphabet, utf8.RuneCountInString(tc.want))
			if err != nil || id != tc.want {
				t.Fatalf("got %q, %v; want %q", id, err, tc.want)
			}
		})
	}
}

func TestRandomReadError(t *testing.T) {
	if _, err := generate(bytes.NewReader(nil), "abc", 1); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
	if _, err := generate(bytes.NewReader(nil), "0123456789abcdef", 1); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestNewGenerator(t *testing.T) {
	g, err := NewGenerator("abc")
	if err != nil {
		t.Fatal(err)
	}
	id, err := g.Generate(32)
	if err != nil {
		t.Fatal(err)
	}
	if len(id) != 32 || strings.Trim(id, "abc") != "" {
		t.Fatalf("invalid ID: %q", id)
	}
	if _, err := NewGenerator("aa"); err == nil {
		t.Fatal("expected duplicate error")
	}
	var zero Generator
	if _, err := zero.Generate(1); err == nil {
		t.Fatal("expected error")
	}
}

func TestPowerOfTwoReadsExactSize(t *testing.T) {
	// 16 is a power of two, so each input byte becomes one character.
	id, err := generate(bytes.NewReader([]byte{0, 15, 16, 31}), "0123456789abcdef", 4)
	if err != nil || id != "0f0f" {
		t.Fatalf("got %q, %v; want 0f0f", id, err)
	}

	id, err = generate(bytes.NewReader([]byte{0, 63, 64}), Alphabet, 3)
	want := string([]byte{Alphabet[0], Alphabet[63], Alphabet[0]})
	if err != nil || id != want {
		t.Fatalf("got %q, %v; want %q", id, err, want)
	}
}
