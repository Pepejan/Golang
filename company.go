package main

type Company struct {
	name     string
	position string
	salary   float64
}

func NewCompany(name, position string, salary float64) Company {
	return Company{name: name, position: position, salary: salary}
}

func (c Company) GetName() string       { return c.name }
func (c *Company) SetName(v string)     { c.name = v }
func (c Company) GetPosition() string   { return c.position }
func (c *Company) SetPosition(v string) { c.position = v }
func (c Company) GetSalary() float64    { return c.salary }
func (c *Company) SetSalary(v float64)  { c.salary = v }
