package main

import (
	"fmt"
	"runtime"
)

func main() {
	// Завдання.
	// 1. Визначити розрядність платформи
	fmt.Println("Розрядність платформи:")
	fmt.Println("GOARCH =", runtime.GOARCH)
}
