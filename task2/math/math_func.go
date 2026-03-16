package calc

import "fmt"

func FindMinimum(x, y, z float64) float64 {
	result := x

	if y < result {
		result = y
	}

	if z < result {
		result = z
	}

	return result
}

func CalculateAverage(x, y, z float64) float64 {
	sum := x + y + z
	avg := sum / 3
	return avg
}

func SolveEquation(a, b float64) (float64, error) {

	if a == 0 {
		return 0, fmt.Errorf("коефіцієнт a не може дорівнювати нулю")
	}

	x := -b / a
	return x, nil
}
