package decorators

import "decorator_pattern/internal/coffee"

type Milk struct {
	coffee coffee.Coffee
}

func NewMilk(c coffee.Coffee) coffee.Coffee {
	return &Milk{
		coffee: c,
	}
}

func (m *Milk) Cost() float64 {
	return m.coffee.Cost() + 1.50
}

func (m *Milk) Description() string {
	return m.coffee.Description() + ", Milk"
}