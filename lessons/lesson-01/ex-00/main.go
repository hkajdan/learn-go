// Exercise 00: Go Syntax Reference
// This file contains basic Go syntax examples for you to study and experiment with

package main

import (
	"fmt"
	"errors"
)

// Main function - entry point of the program
func main() {
	fmt.Println("=== Go Syntax Reference ===")
	
	// 1. Variables with type inference
	name := "Hugo"
	age := 25
	
	fmt.Printf("Name: %s, Age: %d\n", name, age)
	
	// 2. Constants
	const pi = 3.14159
	fmt.Printf("Pi value: %.2f\n", pi)
	
	// 3. Basic data types with explicit declaration
	var (
		count     int     = 10
		price     float64 = 19.99
		active    bool    = true
		message   string  = "Hello"
	)
	
	fmt.Printf("Count: %d, Price: $%.2f, Active: %t, Message: %s\n", 
		count, price, active, message)
	
	// 4. If/else control flow
	if age >= 18 {
		fmt.Println("Adult")
	} else {
		fmt.Println("Minor")
	}
	
	// 5. Switch statement
	switch message {
	case "Hello":
		fmt.Println("Greeting received")
	case "Goodbye":
		fmt.Println("Farewell received")
	default:
		fmt.Println("Unknown message")
	}
	
	// 6. Function with multiple return values
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Division result:", result)
	}
	
	// 7. Testing error case
	result2, err2 := divide(10, 0)
	if err2 != nil {
		fmt.Println("Error:", err2)
	} else {
		fmt.Println("Division result:", result2)
	}
	
	// 8. For loop example
	fmt.Println("\nCounting to 5:")
	for i := 1; i <= 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()
	
	// 9. Array example
	numbers := [3]int{1, 2, 3}
	fmt.Println("Array:", numbers)
	
	// 10. Slice example
	colors := []string{"red", "green", "blue"}
	fmt.Println("Slice:", colors)
}

// Function definition with multiple return values
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}