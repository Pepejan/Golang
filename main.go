package main

import "fmt"

func main() {

	n := ReadInt("\nКількість працівників: ")
	for n <= 0 {
		fmt.Println("Помилка: кількість має бути більше 0.")
		n = ReadInt("Кількість працівників: ")
	}

	workers := ReadWorkersArray(n)

	currentYear := ReadInt("\nПоточний рік (для розрахунку стажу): ")
	currentMonth := ReadInt("Поточний місяць (1-12): ")
	for currentMonth < 1 || currentMonth > 12 {
		fmt.Println("Помилка: місяць має бути від 1 до 12.")
		currentMonth = ReadInt("Поточний місяць (1-12): ")
	}

	fmt.Println("\n========== Список працівників ==========")
	PrintWorkers(workers)

	fmt.Println("\n========== Стаж та заробіток ==========")
	PrintExperience(workers, currentYear, currentMonth)

	maxS, minS := GetWorkersInfo(workers)
	fmt.Println("\n========== Статистика зарплат ==========")
	fmt.Printf("  Найбільша зарплата: %.2f грн\n", maxS)
	fmt.Printf("  Найменша зарплата:  %.2f грн\n", minS)
}
