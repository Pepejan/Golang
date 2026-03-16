package calc

import "testing"

func TestFindMinimum(t *testing.T) {
	value := FindMinimum(10, 5, 20)
	expected := 5.0

	if value != expected {
		t.Errorf("FindMinimum: очікували %.2f, отримали %.2f", expected, value)
	}
}

func TestCalculateAverage(t *testing.T) {
	value := CalculateAverage(2, 4, 6)
	expected := 4.0

	if value != expected {
		t.Errorf("CalculateAverage: очікували %.2f, отримали %.2f", expected, value)
	}
}

func TestSolveEquation_OK(t *testing.T) {
	result, err := SolveEquation(2, -10)
	expected := 5.0

	if err != nil {
		t.Errorf("Неочікувана помилка: %v", err)
	}

	if result != expected {
		t.Errorf("Очікували %.2f, отримали %.2f", expected, result)
	}
}

func TestSolveEquation_Error(t *testing.T) {
	_, err := SolveEquation(0, 5)

	if err == nil {
		t.Error("Очікувалась помилка при a = 0")
	}
}
