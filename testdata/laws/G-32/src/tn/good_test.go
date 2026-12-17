package tn

import "testing"

func BenchmarkLoop(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
	}
}

func BenchmarkAllocsAfterLoopStart(b *testing.B) {
	for b.Loop() {
		b.ReportAllocs()
	}
}

func BenchmarkSubOuterAllocs(b *testing.B) {
	b.ReportAllocs()
	for _, name := range []string{"a", "b"} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
			}
		})
	}
}

func BenchmarkSubInnerAllocs(b *testing.B) {
	for _, name := range []string{"a", "b"} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
			}
		})
	}
}

//tops:ack G-32 external benchmark harness requires the legacy loop
func BenchmarkAckedOuter(b *testing.B) {
	for i := 0; i < b.N; i++ {
	}
}

func BenchmarkAckedLine(b *testing.B) {
	for i := 0; i < b.N; i++ { //tops:ack G-32 external benchmark harness requires legacy loop
	}
}

func BenchmarkAckAllocs(b *testing.B) { //tops:ack G-32 external harness does not report allocations
	for b.Loop() {
	}
}

type helper struct{}

func (helper) BenchmarkMethod(b *testing.B) {
	for i := 0; i < b.N; i++ {
	}
}
