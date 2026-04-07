package main

import (
	"fmt"
	"strings"
	"sync"
)

// реєстр клієнтів банку.

type ClientRegistry struct {
	mu      sync.RWMutex
	clients []*Client
	counter int
}

func NewClientRegistry() *ClientRegistry {
	return &ClientRegistry{}
}

// генерує унікальний номер рахунку
func (r *ClientRegistry) NextAccountNumber() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.counter++
	return fmt.Sprintf("ACC-%04d", r.counter)
}

func (r *ClientRegistry) Add(c *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clients = append(r.clients, c)
}

func (r *ClientRegistry) FindBySurname(surname string) *Client {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.clients {
		if strings.EqualFold(c.Surname(), surname) {
			return c
		}
	}
	return nil
}

func (r *ClientRegistry) FindByAccount(number string) *Client {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.clients {
		if c.Account().Number() == number {
			return c
		}
	}
	return nil
}

func (r *ClientRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.clients)
}
