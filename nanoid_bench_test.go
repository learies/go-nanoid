package nanoid

import "testing"

func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		id, err := New()
		if err != nil {
			b.Fatal(err)
		}
		_ = id
	}
}

func BenchmarkGenerator(b *testing.B) {
	g, err := NewGenerator("0123456789abcdef")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		id, err := g.Generate(16)
		if err != nil {
			b.Fatal(err)
		}
		_ = id
	}
}

func BenchmarkGenerate(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		id, err := Generate("0123456789abcdef", 16)
		if err != nil {
			b.Fatal(err)
		}
		_ = id
	}
}
