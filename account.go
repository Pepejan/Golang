package main

import (
	"fmt"
	"sync"
)

// Account — рахунок клієнта.

type Account struct {
	mu      sync.Mutex
	number  string
	deposit float64
	credit  float64
}

func NewAccount(number string) *Account {
	return &Account{number: number}
}

func (a *Account) Number() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.number
}

func (a *Account) Deposit() float64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.deposit
}

func (a *Account) Credit() float64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.credit
}

// кладе кошти на депозит.
// повертає фактично зараховану суму.
func (a *Account) AddDeposit(amount float64) (float64, error) {
	if amount <= 0 {
		return 0, fmt.Errorf("сума має бути > 0")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.deposit += amount
	return amount, nil
}

// знімає кошти з депозиту.
// повертає фактично знятe.
func (a *Account) TakeDeposit(amount float64) (float64, error) {
	if amount <= 0 {
		return 0, fmt.Errorf("сума має бути > 0")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.deposit < amount {
		return 0, fmt.Errorf("на депозиті лише %.2f грн", a.deposit)
	}
	a.deposit -= amount
	return amount, nil
}

// нараховує кредитний борг.
func (a *Account) TakeCredit(amount float64) (float64, error) {
	if amount <= 0 {
		return 0, fmt.Errorf("сума має бути > 0")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.credit += amount
	return amount, nil
}

// погашає частину або весь борг.
// повертає фактично погашену суму.
func (a *Account) RepayCredit(amount float64) (float64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.credit == 0 {
		return 0, fmt.Errorf("кредит вже повністю погашено")
	}
	if amount > a.credit {
		amount = a.credit
	}
	a.credit -= amount
	return amount, nil
}

func (a *Account) Info() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return fmt.Sprintf("Рахунок: %s | Депозит: %.2f грн | Кредит: %.2f грн",
		a.number, a.deposit, a.credit)
}
