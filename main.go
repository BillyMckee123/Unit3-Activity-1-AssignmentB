// Main.go - Meal Cost Calculator
package main

import (
	"fmt"
)

func main() {
	mealCost := 315.99
	numPeople := 5
	taxRate := 0.13
	tipRate := 0.15

	taxAmount := mealCost * taxRate
	tipAmount := mealCost * tipRate
	totalCost := mealCost + taxAmount + tipAmount
	costPerPerson := totalCost / float64(numPeople)

	fmt.Printf("Subtotal: $%.2f\n", mealCost)
	fmt.Printf("Tax: $%.2f\n", taxAmount)
	fmt.Printf("Tip: $%.2f\n", tipAmount)
	fmt.Printf("Total: $%.2f\n", totalCost)
	fmt.Printf("Cost per person: $%.2f\n", costPerPerson)
}
