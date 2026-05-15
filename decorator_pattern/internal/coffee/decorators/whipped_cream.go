package decorators

import "decorator_pattern/internal/coffee"

// WhippedCream is a concrete decorator.
type WhippedCream struct {
	coffee coffee.Coffee
}

// NewWhippedCream wraps an existing coffee with whipped cream.
func NewWhippedCream(c coffee.Coffee) coffee.Coffee {
	return &WhippedCream{
		coffee: c,
	}
}

func (w *WhippedCream) Cost() float64 {
	return w.coffee.Cost() + 2.00
}

func (w *WhippedCream) Description() string {
	return w.coffee.Description() + ", Whipped Cream"
}