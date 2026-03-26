package main

/*
#cgo CFLAGS: -std=c99
#include "tour.h"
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

func PricePerDay(country, season string) float64 {
	cC := C.CString(country)
	cS := C.CString(season)
	defer C.free(unsafe.Pointer(cC))
	defer C.free(unsafe.Pointer(cS))
	return float64(C.pricePerDay(cC, cS))
}

func CalcTour(country, season string, days, tickets int, guide, luxury bool) float64 {
	cC := C.CString(country)
	cS := C.CString(season)
	defer C.free(unsafe.Pointer(cC))
	defer C.free(unsafe.Pointer(cS))
	g := C.int(0)
	if guide {
		g = 1
	}
	l := C.int(0)
	if luxury {
		l = 1
	}
	return float64(C.calcTour(cC, cS, C.int(days), C.int(tickets), g, l))
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== Калькулятор туру (C + Go) ===")

	fmt.Println("Оберіть країну:")
	fmt.Println("  1 — Болгарія")
	fmt.Println("  2 — Німеччина")
	fmt.Println("  3 — Польща")
	fmt.Print("Ваш вибір: ")
	var countryChoice int
	fmt.Scan(&countryChoice)

	countryMap := map[int]string{1: "bulgaria", 2: "germany", 3: "poland"}
	countryNames := map[int]string{1: "Болгарія", 2: "Німеччина", 3: "Польща"}
	country := countryMap[countryChoice]
	countryName := countryNames[countryChoice]

	fmt.Println("Оберіть сезон:")
	fmt.Println("  1 — Літо")
	fmt.Println("  2 — Зима")
	fmt.Print("Ваш вибір: ")
	var seasonChoice int
	fmt.Scan(&seasonChoice)

	seasonMap := map[int]string{1: "summer", 2: "winter"}
	seasonNames := map[int]string{1: "Літо", 2: "Зима"}
	season := seasonMap[seasonChoice]
	seasonName := seasonNames[seasonChoice]

	fmt.Print("Кількість днів: ")
	var days int
	fmt.Scan(&days)

	fmt.Print("Кількість путівок: ")
	var tickets int
	fmt.Scan(&tickets)

	reader.ReadString('\n')
	fmt.Print("Індивідуальний гід? (так/ні): ")
	guideInput, _ := reader.ReadString('\n')
	guideInput = strings.TrimSpace(strings.ToLower(guideInput))
	guide := guideInput == "так" || guideInput == "yes" || guideInput == "y"

	fmt.Print("Номер люкс? (так/ні): ")
	luxInput, _ := reader.ReadString('\n')
	luxInput = strings.TrimSpace(strings.ToLower(luxInput))
	luxury := luxInput == "так" || luxInput == "yes" || luxInput == "y"

	dayPrice := PricePerDay(country, season)
	base := dayPrice * float64(days) * float64(tickets)
	guideCost := 0.0
	if guide {
		guideCost = 50.0 * float64(days) * float64(tickets)
	}
	luxuryCost := 0.0
	if luxury {
		luxuryCost = base * 0.20
	}
	total := CalcTour(country, season, days, tickets, guide, luxury)

	fmt.Println("\n=== Результат ===")
	fmt.Printf("Країна: %s, %s\n", countryName, seasonName)
	fmt.Printf("Днів: %d, Путівок: %d\n", days, tickets)
	fmt.Printf("Ціна за день: $%.2f\n", dayPrice)
	fmt.Printf("Базова вартість: $%.2f\n", base)
	if guide {
		fmt.Printf("Індивідуальний гід: $%.2f\n", guideCost)
	}
	if luxury {
		fmt.Printf("Націнка люкс (20%%): $%.2f\n", luxuryCost)
	}
	fmt.Printf("Загальна вартість: $%.2f\n", total)
}
