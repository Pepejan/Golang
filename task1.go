package main

import (
	"fmt"
	"math"
)

// LCG генерація цілих чисел
func generateLCG(seed uint32, a uint32, c uint32, m uint64, K int, max int) []int {
	result := make([]int, K)
	X := uint64(seed)

	for i := 0; i < K; i++ {
		X = (uint64(a)*X + uint64(c)) % m
		result[i] = int(X % uint64(max)) // [0, 250)
	}
	return result
}

// Частоти
func frequency(data []int, max int) []int {
	freq := make([]int, max)
	for _, v := range data {
		freq[v]++
	}
	return freq
}

// Ймовірності
func probability(freq []int, K int) []float64 {
	p := make([]float64, len(freq))
	for i := range freq {
		p[i] = float64(freq[i]) / float64(K)
	}
	return p
}

// Математичне сподівання
func mean(data []int) float64 {
	sum := 0
	for _, v := range data {
		sum += v
	}
	return float64(sum) / float64(len(data))
}

// Дисперсія
func variance(data []int, m float64) float64 {
	sum := 0.0
	for _, v := range data {
		sum += math.Pow(float64(v)-m, 2)
	}
	return sum / float64(len(data))
}

// СКВ
func stdDev(varr float64) float64 {
	return math.Sqrt(varr)
}

func main() {
	a := uint32(22695477)
	c := uint32(1)
	m := uint64(1 << 32)
	K := 40000
	maxVal := 250
	seed := uint32(12345)

	// Генерація
	data := generateLCG(seed, a, c, m, K, maxVal)

	// Обробка
	freq := frequency(data, maxVal)
	prob := probability(freq, K)
	meanVal := mean(data)
	varianceVal := variance(data, meanVal)
	std := stdDev(varianceVal)

	// Вивід
	fmt.Println("Математичне сподівання:", meanVal)
	fmt.Println("Дисперсія:", varianceVal)
	fmt.Println("СКВ:", std)

	fmt.Println("\nПерші 10 значень:", data[:10])
	fmt.Println("Перші 10 частот:", freq[:10])
	fmt.Println("Перші 10 ймовірностей:", prob[:10])
}
