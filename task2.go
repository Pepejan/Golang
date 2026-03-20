package main

import (
	"fmt"
)

// LCG генерація дійсних чисел [0,1)
func generateLCGFloat(seed uint32, a uint32, c uint32, m uint64, K int) []float64 {
	result := make([]float64, K)
	X := uint64(seed)

	for i := 0; i < K; i++ {
		X = (uint64(a)*X + uint64(c)) % m
		result[i] = float64(X) / float64(m)
	}
	return result
}

func main() {
	a := uint32(22695477)
	c := uint32(1)
	m := uint64(1 << 32)
	K := 40000
	seed := uint32(12345)

	data := generateLCGFloat(seed, a, c, m, K)

	fmt.Println("Перші 10 значень:", data[:10])
}
