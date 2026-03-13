package main

import "fmt"

func task9() {
	var first, second bool
	var third bool = true
	fourth := !third
	var fifth = true

	fmt.Println("first  = ", first)       // false ---------- Автоматична ініціалізація змінної типу bool задає значення false
	fmt.Println("second = ", second)      // false ---------- Автоматична ініціалізація змінної типу bool задає значення false
	fmt.Println("third  = ", third)       // true  ---------- Явна ініціалізація змінної типу bool задає значення true
	fmt.Println("fourth = ", fourth)      // false ---------- fourth отримує значення, що є логічним запереченням змінної third, яка дорівнює true. Отже, fourth буде false
	fmt.Println("fifth  = ", fifth, "\n") // true  ---------- Короткий запис ініціалізації змінної типу bool задає значення true

	fmt.Println("!true  = ", !true)        // false---------- Логічне заперечення змінної true дає результат false
	fmt.Println("!false = ", !false, "\n") // true---------- Логічне заперечення змінної false дає результат true

	fmt.Println("true && true   = ", true && true)         // true --------- Логічне І (AND) між true і true дає результат true
	fmt.Println("true && false  = ", true && false)        // false --------- Логічне І (AND) між true і false дає результат false
	fmt.Println("false && false = ", false && false, "\n") // false --------- Логічне І (AND) між false і false дає результат false

	fmt.Println("true || true   = ", true || true)         // true --------- Логічне АБО (OR) між true і true дає результат true
	fmt.Println("true || false  = ", true || false)        // true --------- Логічне АБО (OR) між true і false дає результат true
	fmt.Println("false || false = ", false || false, "\n") // false --------- Логічне АБО (OR) між false і false дає результат false

	fmt.Println("2 < 3  = ", 2 < 3)        // true ---------- 2 менше 3, тому результат true
	fmt.Println("3 <= 3 = ", 3 <= 3)       // true ---------- 3 менше або дорівнює 3, тому результат true
	fmt.Println("2 > 3  = ", 2 > 3)        // false --------- 2 більше 3, тому результат false
	fmt.Println("3 < 3  = ", 3 < 3)        // false	--------- 3 менше 3, тому результат false
	fmt.Println("3 <= 3 = ", 3 <= 3)       // true	--------- 3 менше або дорівнює 3, тому результат true
	fmt.Println("3 > 3  = ", 3 > 3)        // false --------- 3 більше 3, тому результат false
	fmt.Println("3 >= 3 = ", 3 >= 3)       // true --------- 3 більше або дорівнює 3, тому результат true
	fmt.Println("2 == 3 = ", 2 == 3)       // false --------- 2 дорівнює 3, тому результат false
	fmt.Println("3 == 3 = ", 3 == 3)       // true --------- 3 дорівнює 3, тому результат true
	fmt.Println("2 != 3 = ", 2 != 3)       // true --------- 2 не дорівнює 3, тому результат true
	fmt.Println("3 != 3 = ", 3 != 3, "\n") // false --------- 3 не не дорівнює 3, тому результат false

	// Завдання.
	// 1. Пояснити результати операцій
}
