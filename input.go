package main

import (
	"bufio"
	"fmt"
	"os"
)

var reader = bufio.NewReader(os.Stdin)

func ReadLine(prompt string) string {
	fmt.Print(prompt)
	line, _ := reader.ReadString('\n')
	for len(line) > 0 && (line[len(line)-1] == '\n' || line[len(line)-1] == '\r') {
		line = line[:len(line)-1]
	}
	return line
}

func ReadInt(prompt string) int {
	for {
		fmt.Print(prompt)
		var v int
		_, err := fmt.Fscan(reader, &v)
		reader.ReadString('\n')
		if err == nil {
			return v
		}
		fmt.Println("  Помилка: введіть ціле число.")
	}
}

func ReadFloat(prompt string) float64 {
	for {
		fmt.Print(prompt)
		var v float64
		_, err := fmt.Fscan(reader, &v)
		reader.ReadString('\n')
		if err == nil {
			return v
		}
		fmt.Println("  Помилка: введіть число.")
	}
}

func ReadWorkersArray(n int) []Worker {
	workers := make([]Worker, n)
	for i := 0; i < n; i++ {
		fmt.Printf("\n--- Працівник #%d ---\n", i+1)
		name := ReadLine("  Прізвище та ініціали: ")
		year := ReadInt("  Рік початку роботи: ")
		month := ReadInt("  Місяць початку роботи (1-12): ")
		for month < 1 || month > 12 {
			fmt.Println("  Помилка: місяць має бути від 1 до 12.")
			month = ReadInt("  Місяць початку роботи (1-12): ")
		}
		workPlace := ReadLine("  Місце роботи: ")

		fmt.Println("  Дані компанії:")
		compName := ReadLine("    Назва компанії: ")
		position := ReadLine("    Посада: ")
		salary := ReadFloat("    Зарплата: ")

		company := NewCompany(compName, position, salary)
		workers[i] = NewWorker(name, year, month, workPlace, company)
	}
	return workers
}
