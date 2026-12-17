package tp

import "testing"

func BenchmarkLegacy(b *testing.B) { // want "ReportAllocs"
	for i := 0; i < b.N; i++ { // want "legacy b.N"
	}
}

func BenchmarkNoLoop(b *testing.B) { // want "b.Loop"
	b.ReportAllocs()
}

func BenchmarkNoAllocs(b *testing.B) { // want "ReportAllocs"
	for b.Loop() {
	}
}

func BenchmarkSubLegacy(b *testing.B) {
	b.ReportAllocs()
	for _, name := range []string{"a"} {
		b.Run(name, func(b *testing.B) {
			for i := 0; i < b.N; i++ { // want "legacy b.N"
			}
		})
	}
}

func BenchmarkSubMissing(b *testing.B) {
	for _, name := range []string{"a"} {
		b.Run(name, func(b *testing.B) { // want "ReportAllocs"
			for b.Loop() {
			}
		})
	}
}

func BenchmarkBadAck(b *testing.B) { // want "ReportAllocs"
	for i := 0; i < b.N; i++ { // want "legacy b.N"
		//tops:ack G-32 two words
	}
}


type helper struct{}

func (helper) BenchmarkMethod(b *testing.B) {}

func BenchmarkTestFileOnly(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
	}
}
