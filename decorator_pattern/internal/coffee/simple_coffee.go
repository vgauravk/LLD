package coffee

type SimpleCoffee struct{}

func NewSimpleCoffee() Coffee {
	return &SimpleCoffee{}
}

func (s *SimpleCoffee) Description() string {
	return "Simple Coffee"
}

func (s *SimpleCoffee) Cost() float64 {
	return 100.0
}
