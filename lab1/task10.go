package main

import "fmt"

func main() {
	var chartype int8 = 'R'

	fmt.Printf("Code '%c' - %d\n", chartype, chartype)

	// Завдання.
	// 1. Вивести українську літеру 'Ї'
	// 2. Пояснити призначення типу "rune"
	fmt.Printf("Code '%c' - %d\n", 'Ї', 'Ї')
	fmt.Println("\nТип 'rune' - це синонім для int32, який використовується для представлення\nUnicode кодів символів. Він дозволяє зберігати будь-який символ з набору Unicode,\nвключаючи українські літери та інші символи з різних мов.")

}
