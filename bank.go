package main

import (
	"fmt"
	"sync"
)

// власний капітал і зведена статистика.

type Bank struct {
	mu           sync.Mutex
	name         string
	ownFunds     float64
	totalDeposit float64
	totalCredit  float64
}

func NewBank(name string, ownFunds float64) *Bank {
	return &Bank{name: name, ownFunds: ownFunds}
}

func (b *Bank) Name() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.name
}

func (b *Bank) SetName(name string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.name = name
}

func (b *Bank) OwnFunds() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.ownFunds
}

func (b *Bank) TotalDeposit() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.totalDeposit
}

func (b *Bank) TotalCredit() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.totalCredit
}

// клієнт кладе гроші на депозит.
func (b *Bank) ProcessDeposit(acc *Account, amount float64) error {
	delta, err := acc.AddDeposit(amount)
	if err != nil {
		return err
	}
	b.mu.Lock()
	b.ownFunds += delta
	b.totalDeposit += delta
	b.mu.Unlock()
	return nil
}

// клієнт знімає кошти з депозиту.
func (b *Bank) ProcessWithdrawal(acc *Account, amount float64) error {
	b.mu.Lock()
	if b.ownFunds < amount {
		b.mu.Unlock()
		return fmt.Errorf("банк не має достатньо ліквідних коштів")
	}
	b.mu.Unlock()

	delta, err := acc.TakeDeposit(amount)
	if err != nil {
		return err
	}
	b.mu.Lock()
	b.ownFunds -= delta
	b.totalDeposit -= delta
	b.mu.Unlock()
	return nil
}

// банк видає кредит клієнту.
func (b *Bank) ProcessCreditIssuance(acc *Account, amount float64) error {
	b.mu.Lock()
	if b.ownFunds < amount {
		b.mu.Unlock()
		return fmt.Errorf("банк не має коштів для видачі кредиту (є %.2f грн)", b.ownFunds)
	}
	b.mu.Unlock()

	delta, err := acc.TakeCredit(amount)
	if err != nil {
		return err
	}
	b.mu.Lock()
	b.ownFunds -= delta
	b.totalCredit += delta
	b.mu.Unlock()
	return nil
}

// клієнт погашає кредит.
func (b *Bank) ProcessCreditRepayment(acc *Account, amount float64) error {
	delta, err := acc.RepayCredit(amount)
	if err != nil {
		return err
	}
	b.mu.Lock()
	b.ownFunds += delta
	b.totalCredit -= delta
	b.mu.Unlock()
	return nil
}

func (b *Bank) Info(clientCount int) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return fmt.Sprintf(
		"  Банк:           %s\n"+
			"  Власні кошти:   %.2f грн\n"+
			"  Всього депозитів: %.2f грн\n"+
			"  Всього кредитів:  %.2f грн\n"+
			"  Клієнтів:       %d",
		b.name, b.ownFunds, b.totalDeposit, b.totalCredit, clientCount,
	)
}
