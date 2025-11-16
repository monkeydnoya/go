package main

import "testing"

func BenchmarkAllocation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Do()
	}
}
