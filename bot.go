package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	depositGoal = 2000.0 // бот завершує після накопичення цієї суми
	botInterval = time.Second
)

// запускає клієнтів як автономних ботів у горутинах.

type BotRunner struct {
	wg *sync.WaitGroup
}

func NewBotRunner() *BotRunner {
	return &BotRunner{wg: &sync.WaitGroup{}}
}

// запускає бота, що накопичує депозит.
// Завершується, коли депозит сягає depositGoal.
func (br *BotRunner) RunDepositBot(bank *Bank, client *Client) {
	br.wg.Add(1)
	go func() {
		defer br.wg.Done()
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		acc := client.Account()
		tag := fmt.Sprintf("[ДЕПОЗИТ] %-20s", client.FullName())

		fmt.Printf("%s → розпочав роботу\n", tag)

		for {
			time.Sleep(botInterval)
			amount := float64(rng.Intn(500) + 100)

			if rng.Intn(2) == 0 {
				// Покласти гроші
				if err := bank.ProcessDeposit(acc, amount); err != nil {
					fmt.Printf("%s ✗ поповнення: %v\n", tag, err)
					continue
				}
				dep := acc.Deposit()
				fmt.Printf("%s ↑ +%.0f грн | депозит: %.2f грн\n", tag, amount, dep)

				if dep >= depositGoal {
					fmt.Printf("%s ★ досяг ліміту %.0f грн — завершення\n", tag, depositGoal)
					return
				}
			} else {
				// Зняти гроші
				if err := bank.ProcessWithdrawal(acc, amount); err != nil {
					fmt.Printf("%s ✗ зняття: %v\n", tag, err)
					continue
				}
				fmt.Printf("%s ↓ -%.0f грн | депозит: %.2f грн\n", tag, amount, acc.Deposit())
			}
		}
	}()
}

// запускає бота, що бере і погашає кредит.
func (br *BotRunner) RunCreditBot(bank *Bank, client *Client) {
	br.wg.Add(1)
	go func() {
		defer br.wg.Done()
		rng := rand.New(rand.NewSource(time.Now().UnixNano() + 999))
		acc := client.Account()
		tag := fmt.Sprintf("[КРЕДИТ]  %-20s", client.FullName())

		fmt.Printf("%s → розпочав роботу\n", tag)

		for {
			time.Sleep(botInterval)
			amount := float64(rng.Intn(300) + 50)

			if rng.Intn(2) == 0 {
				// Взяти кредит
				if err := bank.ProcessCreditIssuance(acc, amount); err != nil {
					fmt.Printf("%s ✗ кредит: %v\n", tag, err)
					continue
				}
				fmt.Printf("%s ↑ +%.0f грн | борг: %.2f грн\n", tag, amount, acc.Credit())
			} else {
				// Погасити кредит
				if err := bank.ProcessCreditRepayment(acc, amount); err != nil {
					fmt.Printf("%s ✗ погашення: %v\n", tag, err)
					continue
				}
				credit := acc.Credit()
				fmt.Printf("%s ↓ -%.0f грн | борг: %.2f грн\n", tag, amount, credit)

				if credit == 0 {
					fmt.Printf("%s ★ кредит повністю погашено — завершення\n", tag)
					return
				}
			}
		}
	}()
}

func (br *BotRunner) Wait() {
	br.wg.Wait()
}
