package main

import (
	"fmt"
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	// TODO: Ask user for two numbers and an operation
	reader := bufio.NewReader(os.Stdin)
	
	// TODO: Parse input and convert to appropriate types
	// var num1, num2 float64
	// var operation string
	
	// TODO: Use switch statement to perform the requested operation
	// result, err := performOperation(num1, num2, operation)
	
	// TODO: Handle errors gracefully
	// if err != nil {
	//     fmt.Println("Error:", err)
	//     return
	// }
	
	// TODO: Print formatted result
	// fmt.Printf("%.2f %s %.2f = %.2f\n", num1, operation, num2, result)
}

// TODO: Implement operation functions
// func add(a, b float64) (float64, error) {
//     return a + b, nil
// }

// func subtract(a, b float64) (float64, error) {
//     return a - b, nil
// }

// func multiply(a, b float64) (float64, error) {
//     return a * b, nil
// }

// func divide(a, b float64) (float64, error) {
//     if b == 0 {
//         return 0, fmt.Errorf("cannot divide by zero")
//     }
//     return a / b, nil
// }

// TODO: Implement main operation dispatcher
// func performOperation(a, b float64, op string) (float64, error) {
//     switch op {
//     case "+":
//         return add(a, b)
//     case "-":
//         return subtract(a, b)
//     case "*":
//         return multiply(a, b)
//     case "/":
//         return divide(a, b)
//     default:
//         return 0, fmt.Errorf("unknown operation: %s", op)
//     }
// }
