package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const separator = "───────────────────────────────────────────────────────"

// Menu — консольний UI.
type Menu struct {
	reader   *bufio.Reader
	bank     *Bank
	registry *ClientRegistry
	bots     *BotRunner
}

func NewMenu() *Menu {
	return &Menu{
		reader:   bufio.NewReader(os.Stdin),
		registry: NewClientRegistry(),
		bots:     NewBotRunner(),
	}
}

func (m *Menu) readLine(prompt string) string {
	fmt.Print(prompt)
	line, _ := m.reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func (m *Menu) readFloat(prompt string) float64 {
	fmt.Print(prompt)
	var v float64
	fmt.Scan(&v)
	m.reader.ReadString('\n')
	return v
}

func (m *Menu) requireBank() bool {
	if m.bank == nil {
		fmt.Println("  ⚠️  Спочатку створіть банк (пункт 1)!")
		return false
	}
	return true
}

func (m *Menu) Run() {
	fmt.Println()
	fmt.Println("  Ласкаво просимо до Банківської Системи на Go!")

	for {
		fmt.Println()
		m.printMenu()

		choice := m.readLine("")
		fmt.Println()

		switch choice {
		case "1":
			m.createBank()
		case "2":
			m.addCreditBot()
		case "3":
			m.addDepositBot()
		case "4":
			m.findBySurname()
		case "5":
			m.findByAccount()
		case "6":
			m.showBankInfo()
		case "0":
			fmt.Println("  👋 До побачення!")
			return
		default:
			fmt.Println("  ⚠️  Невірний вибір. Спробуйте ще раз.")
		}
	}
}

func (m *Menu) printMenu() {
	fmt.Println(separator)
	fmt.Println("  🏦  БАНКІВСЬКА СИСТЕМА — МЕНЮ")
	fmt.Println(separator)
	fmt.Println("  1. Створити банк")
	fmt.Println("  2. Додати клієнта-бота (кредити)")
	fmt.Println("  3. Додати клієнта-бота (депозити)")
	fmt.Println("  4. Знайти клієнта за прізвищем")
	fmt.Println("  5. Знайти клієнта за номером рахунку")
	fmt.Println("  6. Стан банку")
	fmt.Println("  0. Завершити")
	fmt.Println(separator)
	fmt.Print("  Вибір: ")
}

func (m *Menu) createBank() {
	name := m.readLine("  Назва банку: ")
	funds := m.readFloat("  Початковий капітал (грн): ")

	m.bank = NewBank(name, funds)
	fmt.Println(separator)
	fmt.Printf("  ✅ Банк \"%s\" створено!\n", m.bank.Name())
	fmt.Println(m.bank.Info(m.registry.Count()))
}

func (m *Menu) addCreditBot() {
	if !m.requireBank() {
		return
	}
	client := m.buildClient()
	m.bots.RunCreditBot(m.bank, client)
	fmt.Printf("  ✅ Кредитний бот %s запущено (рахунок %s)\n",
		client.FullName(), client.Account().Number())
}

func (m *Menu) addDepositBot() {
	if !m.requireBank() {
		return
	}
	client := m.buildClient()
	m.bots.RunDepositBot(m.bank, client)
	fmt.Printf("  ✅ Депозитний бот %s запущено (рахунок %s)\n",
		client.FullName(), client.Account().Number())
}

func (m *Menu) buildClient() *Client {
	name := m.readLine("  Ім'я: ")
	surname := m.readLine("  Прізвище: ")
	acc := NewAccount(m.registry.NextAccountNumber())
	client := NewClient(name, surname, acc)
	m.registry.Add(client)
	return client
}

func (m *Menu) findBySurname() {
	if !m.requireBank() {
		return
	}
	surname := m.readLine("  Прізвище клієнта: ")
	c := m.registry.FindBySurname(surname)
	if c == nil {
		fmt.Printf("  ❌ Клієнта з прізвищем \"%s\" не знайдено\n", surname)
		return
	}
	fmt.Println(separator)
	fmt.Println(c.Info())
}

func (m *Menu) findByAccount() {
	if !m.requireBank() {
		return
	}
	number := m.readLine("  Номер рахунку: ")
	c := m.registry.FindByAccount(number)
	if c == nil {
		fmt.Printf("  ❌ Рахунок \"%s\" не знайдено\n", number)
		return
	}
	fmt.Println(separator)
	fmt.Println(c.Info())
}

func (m *Menu) showBankInfo() {
	if !m.requireBank() {
		return
	}
	fmt.Println(separator)
	fmt.Println(m.bank.Info(m.registry.Count()))
}
