package main

import "fmt"

func FindMin(x, y, z float64) float64 {
	minValue := x

	if y < minValue {
		minValue = y
	}

	if z < minValue {
		minValue = z
	}

	return minValue
}

func CalcAverage(x, y, z float64) float64 {
	sum := x + y + z
	return sum / 3
}

func LinearSolve(a, b float64) (float64, error) {
	if a == 0 {
		return 0, fmt.Errorf("помилка: коефіцієнт a не може бути 0")
	}

	x := -b / a
	return x, nil
}

func main() {

	num1 := 11.8
	num2 := 5.2
	num3 := 6.7

	coefA := 2.0
	coefB := -10.0

	minNumber := FindMin(num1, num2, num3)
	fmt.Printf("Найменше число: %.2f\n", minNumber)

	average := CalcAverage(num1, num2, num3)
	fmt.Printf("Середнє арифметичне: %.2f\n", average)

	x, err := LinearSolve(coefA, coefB)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Розв’язок рівняння %.2fx + %.2f = 0 -> x = %.2f\n", coefA, coefB, x)
}
