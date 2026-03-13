package main

import "fmt"

func main() {
	variable8 := int8(127)
	variable16 := int16(16383)

	fmt.Println("Приведення типів\n")

	fmt.Printf("variable8         = %-5d = %.16b\n", variable8, variable8)
	fmt.Printf("variable16        = %-5d = %.16b\n", variable16, variable16)
	fmt.Printf("uint16(variable8) = %-5d = %.16b\n", uint16(variable8), uint16(variable8))
	fmt.Printf("uint8(variable16) = %-5d = %.16b\n", uint8(variable16), uint8(variable16))

	// Завдання
	var a int8 = 10
	var b int16 = 20

	fmt.Println("\nАрифметичні операції з різними типами:")

	fmt.Println("a + b =", int16(a)+b)
	fmt.Println("a - b =", int16(a)-b)
	fmt.Println("a * b =", int16(a)*b)
	fmt.Println("a / b =", int16(a)/b)
}
