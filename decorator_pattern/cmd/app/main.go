package main

import (
	"fmt"

	"decorator_pattern/internal/coffee"
	"decorator_pattern/internal/coffee/decorators"
)

func main() {
	// Base coffee
	var myCoffee coffee.Coffee = coffee.NewSimpleCoffee()
	fmt.Printf("%s -> $%.2f\n", myCoffee.Description(), myCoffee.Cost())

	// Add milk
	myCoffee = decorators.NewMilk(myCoffee)
	fmt.Printf("%s -> $%.2f\n", myCoffee.Description(), myCoffee.Cost())

	// Add sugar
	myCoffee = decorators.NewSugar(myCoffee)
	fmt.Printf("%s -> $%.2f\n", myCoffee.Description(), myCoffee.Cost())

	// Add whipped cream
	myCoffee = decorators.NewWhippedCream(myCoffee)
	fmt.Printf("%s -> $%.2f\n", myCoffee.Description(), myCoffee.Cost())
}