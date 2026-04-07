package main

import (
	"fmt"
	"sync"
)

// особисті дані клієнта та його рахунок.

type Client struct {
	mu      sync.RWMutex
	name    string
	surname string
	account *Account
}

func NewClient(name, surname string, account *Account) *Client {
	return &Client{
		name:    name,
		surname: surname,
		account: account,
	}
}

func (c *Client) Name() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.name
}

func (c *Client) Surname() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.surname
}

func (c *Client) SetName(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.name = name
}

func (c *Client) SetSurname(surname string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.surname = surname
}

func (c *Client) Account() *Account {
	return c.account
}

func (c *Client) FullName() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return fmt.Sprintf("%s %s", c.name, c.surname)
}

func (c *Client) Info() string {
	c.mu.RLock()
	name := c.name
	surname := c.surname
	c.mu.RUnlock()

	return fmt.Sprintf(
		"  Клієнт:  %s %s\n  %s",
		name, surname, c.account.Info(),
	)
}
