package main

import "fmt"

func PrintWorker(w Worker) {
	fmt.Printf("  Ім'я:           %s\n", w.GetName())
	fmt.Printf("  Початок роботи: %02d/%d\n", w.GetMonth(), w.GetYear())
	fmt.Printf("  Місце роботи:   %s\n", w.GetWorkPlace())
	fmt.Printf("  Компанія:       %s\n", w.GetCompany().GetName())
	fmt.Printf("  Посада:         %s\n", w.GetWorkerPosition())
	fmt.Printf("  Зарплата:       %.2f грн\n", w.GetCompany().GetSalary())
}

func PrintWorkers(workers []Worker) {
	for i, w := range workers {
		fmt.Printf("\n[%d] ", i+1)
		PrintWorker(w)
	}
}

func PrintExperience(workers []Worker, currentYear, currentMonth int) {
	for i, w := range workers {
		exp := w.GetWorkExperience(currentYear, currentMonth)
		total := w.GetTotalMoney(currentYear, currentMonth)
		fmt.Printf("[%d] %s: стаж %d міс., загальний заробіток %.2f грн\n",
			i+1, w.GetName(), exp, total)
	}
}

func GetWorkersInfo(workers []Worker) (maxSalary, minSalary float64) {
	if len(workers) == 0 {
		return 0, 0
	}
	maxSalary = workers[0].GetCompany().GetSalary()
	minSalary = workers[0].GetCompany().GetSalary()
	for _, w := range workers[1:] {
		s := w.GetCompany().GetSalary()
		if s > maxSalary {
			maxSalary = s
		}
		if s < minSalary {
			minSalary = s
		}
	}
	return
}
