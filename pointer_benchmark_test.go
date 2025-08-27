package main

import (
	"fmt"
	"testing"
	"unsafe"
)

// Size constants
const (
	KB = 1 << 10
	MB = 1 << 20
)

// TinyStruct: ~100 bytes
type TinyStruct struct {
	data [25]int32 // 4 * 25 = 100 bytes
}

// SmallStruct: ~10KB
type SmallStruct struct {
	data [10 * KB]byte // 10KB
}

// MediumStruct: ~3MB (1-5MB range)
type MediumStruct struct {
	data [3 * MB]byte // 3MB
}

// LargeStruct: ~10MB (>5MB)
type LargeStruct struct {
	data [10 * MB]byte // 10MB
}

// Print struct sizes
func init() {
	fmt.Printf("Size of TinyStruct: %d bytes (%.2f KB)\n",
		unsafe.Sizeof(TinyStruct{}),
		float64(unsafe.Sizeof(TinyStruct{}))/1024.0)

	fmt.Printf("Size of SmallStruct: %d bytes (%.2f KB)\n",
		unsafe.Sizeof(SmallStruct{}),
		float64(unsafe.Sizeof(SmallStruct{}))/1024.0)

	fmt.Printf("Size of MediumStruct: %d bytes (%.2f MB)\n",
		unsafe.Sizeof(MediumStruct{}),
		float64(unsafe.Sizeof(MediumStruct{}))/float64(MB))

	fmt.Printf("Size of LargeStruct: %d bytes (%.2f MB)\n\n",
		unsafe.Sizeof(LargeStruct{}),
		float64(unsafe.Sizeof(LargeStruct{}))/float64(MB))
}

// Pass by value functions
func passTinyByValue(t TinyStruct) {
	t.data[0] = 42
}

func passSmallByValue(s SmallStruct) {
	s.data[0] = 42
}

func passMediumByValue(m MediumStruct) {
	m.data[0] = 42
}

func passLargeByValue(l LargeStruct) {
	l.data[0] = 42
}

// Pass by reference functions
func passTinyByRef(t *TinyStruct) {
	t.data[0] = 42
}

func passSmallByRef(s *SmallStruct) {
	s.data[0] = 42
}

func passMediumByRef(m *MediumStruct) {
	m.data[0] = 42
}

func passLargeByRef(l *LargeStruct) {
	l.data[0] = 42
}

// Benchmark functions for tiny struct
func BenchmarkTinyByValue(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		t := TinyStruct{}
		passTinyByValue(t)
	}
}

func BenchmarkTinyByRef(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		t := &TinyStruct{}
		passTinyByRef(t)
	}
}

// Benchmark functions for small struct
func BenchmarkSmallByValue(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s := SmallStruct{}
		passSmallByValue(s)
	}
}

func BenchmarkSmallByRef(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s := &SmallStruct{}
		passSmallByRef(s)
	}
}

// Benchmark functions for medium struct (1-5MB)
func BenchmarkMediumByValue(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := MediumStruct{}
		passMediumByValue(m)
	}
}

func BenchmarkMediumByRef(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := &MediumStruct{}
		passMediumByRef(m)
	}
}

// Benchmark functions for large struct (>5MB)
func BenchmarkLargeByValue(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l := LargeStruct{}
		passLargeByValue(l)
	}
}

func BenchmarkLargeByRef(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l := &LargeStruct{}
		passLargeByRef(l)
	}
}

// Test function to ensure the benchmarks are correct
func TestPassingMethods(t *testing.T) {
	// Test tiny struct
	tiny := TinyStruct{}
	passTinyByValue(tiny)
	if tiny.data[0] != 0 {
		t.Error("passTinyByValue modified the original struct")
	}
	passTinyByRef(&tiny)
	if tiny.data[0] != 42 {
		t.Error("passTinyByRef did not modify the original struct")
	}

	fmt.Println("\n--- All tests completed successfully ---")
}
