package main

import (
	"fmt"
	mathcalc "task2/math"
)

func main() {

	n1 := 11.8
	n2 := 5.2
	n3 := 6.7

	a := 2.0
	b := -10.0

	min := mathcalc.FindMinimum(n1, n2, n3)
	fmt.Printf("Найменше число серед (%.2f, %.2f, %.2f): %.2f\n", n1, n2, n3, min)

	average := mathcalc.CalculateAverage(n1, n2, n3)
	fmt.Printf("Середнє арифметичне: %.2f\n", average)

	x, err := mathcalc.SolveEquation(a, b)

	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	fmt.Printf("Рівняння %.2fx + %.2f = 0 має розв'язок x = %.2f\n", a, b, x)
}
