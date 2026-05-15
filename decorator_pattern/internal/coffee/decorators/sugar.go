package decorators

import "decorator_pattern/internal/coffee"

type Sugar struct {
	coffee coffee.Coffee
}

func NewSugar(c coffee.Coffee) coffee.Coffee {
	return &Sugar{
		coffee: c,
	}
}

func (s *Sugar) Cost() float64 {
	return s.coffee.Cost() + 0.50
}

func (s *Sugar) Description() string {
	return s.coffee.Description() + ", Sugar"
}
