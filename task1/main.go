package main

/*
#cgo CFLAGS: -std=c99
#include "glass.h"
#include <stdlib.h>
*/
import "C"
import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unsafe"
)

// Go-обгортки над C функціями

func PricePerSqCm(material string, chambers int) float64 {
	cMat := C.CString(material)
	defer C.free(unsafe.Pointer(cMat))
	return float64(C.pricePerSqCm(cMat, C.int(chambers)))
}

func CalcGlass(width, height float64, material string, chambers int) float64 {
	cMat := C.CString(material)
	defer C.free(unsafe.Pointer(cMat))
	return float64(C.calcGlass(C.double(width), C.double(height), cMat, C.int(chambers)))
}

func CalcTotal(glassPrice float64, windowsill bool) float64 {
	sill := C.int(0)
	if windowsill {
		sill = 1
	}
	return float64(C.calcTotal(C.double(glassPrice), sill))
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== Калькулятор склопакета (Варіант 2 — C + Go) ===")

	var width, height float64
	fmt.Print("Введіть ширину вікна (см): ")
	fmt.Scan(&width)

	fmt.Print("Введіть висоту вікна (см): ")
	fmt.Scan(&height)

	fmt.Println("Оберіть матеріал:")
	fmt.Println("  1 — Дерево")
	fmt.Println("  2 — Метал")
	fmt.Println("  3 — Металопластик")
	fmt.Print("Ваш вибір: ")
	var matChoice int
	fmt.Scan(&matChoice)

	materialMap := map[int]string{1: "wood", 2: "metal", 3: "metalplas"}
	materialNames := map[int]string{1: "Дерево", 2: "Метал", 3: "Металопластик"}
	material := materialMap[matChoice]
	materialName := materialNames[matChoice]

	fmt.Println("Оберіть тип склопакета:")
	fmt.Println("  1 — Однокамерний")
	fmt.Println("  2 — Двокамерний")
	fmt.Print("Ваш вибір: ")
	var chambers int
	fmt.Scan(&chambers)

	chamberName := "Однокамерний"
	if chambers == 2 {
		chamberName = "Двокамерний"
	}

	reader.ReadString('\n')
	fmt.Print("Чи потрібне підвіконня? (так/ні): ")
	sillInput, _ := reader.ReadString('\n')
	sillInput = strings.TrimSpace(strings.ToLower(sillInput))
	windowsill := sillInput == "так" || sillInput == "yes" || sillInput == "y"

	glass := CalcGlass(width, height, material, chambers)
	total := CalcTotal(glass, windowsill)
	area := width * height / 100.0
	price := PricePerSqCm(material, chambers)

	fmt.Println("\n=== Результат ===")
	fmt.Printf("Розмір: %.0f x %.0f см\n", width, height)
	fmt.Printf("Площа: %.2f см²\n", area)
	fmt.Printf("Матеріал: %s, %s\n", materialName, chamberName)
	fmt.Printf("Ціна за см²: %.2f грн\n", price)
	fmt.Printf("Вартість склопакета: %.2f грн\n", glass)
	if windowsill {
		fmt.Printf("Підвіконня: 350.00 грн\n")
	}
	fmt.Printf("Загальна вартість: %.2f грн\n", total)
}
