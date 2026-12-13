package nanoid

import "testing"

// BenchmarkNew measures how long it takes to generate an ID with the default settings.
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

// BenchmarkNewGenerator measures the cost of checking the hex alphabet and creating a generator.
func BenchmarkNewGenerator(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := NewGenerator("0123456789abcdef"); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkGenerator measures the cost of generating a hex ID with an existing generator.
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

// BenchmarkGenerate includes the cost of checking the hex alphabet for each ID.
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

// BenchmarkParallel measures ID generation when goroutines share one generator.
func BenchmarkParallel(b *testing.B) {
	g, err := NewGenerator("0123456789abcdef")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, err := g.Generate(16); err != nil {
				b.Error(err)
				return
			}
		}
	})
}
