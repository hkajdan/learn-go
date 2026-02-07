package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	operations := []string{"+", "-", "x", "/"}
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("First number:")
	firstNumberInput, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Input error", err)
		return
	}
	firstNumberInput = strings.TrimSpace(firstNumberInput)
	firstNumber, err := strconv.ParseFloat(firstNumberInput, 64)
	if err != nil {
		fmt.Println("Enter a number", err)
		return
	}
	fmt.Println("Second number:")
	secondNumberInput, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Input error", err)
		return
	}
	secondNumberInput = strings.TrimSpace(secondNumberInput)
	secondNumber, err := strconv.ParseFloat(secondNumberInput, 64)
	if err != nil {
		fmt.Println("Enter a number", err)
		return
	}

	fmt.Println("Choose an operation: (x, +, -, /")
	operationInput, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Input error")
		return
	}
	operationInput = strings.TrimSpace(operationInput)

	if !slices.Contains(operations, operationInput) {
		fmt.Println("Not a valid operation")
		return
	}

	operation := operationInput

	result, err := performOperation(firstNumber, secondNumber, operation)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("%.2f %s %.2f = %.2f\n", firstNumber, operation, secondNumber, result)
}

func add(a, b float64) (float64, error) {
	return a + b, nil
}

func subtract(a, b float64) (float64, error) {
	return a - b, nil
}

func multiply(a, b float64) (float64, error) {
	return a * b, nil
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

func performOperation(a, b float64, op string) (float64, error) {
	switch op {
	case "+":
		return add(a, b)
	case "-":
		return subtract(a, b)
	case "x":
		return multiply(a, b)
	case "/":
		return divide(a, b)
	default:
		return 0, fmt.Errorf("unknown operation: %s", op)
	}
}
