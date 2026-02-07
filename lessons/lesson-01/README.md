# Lesson 1: Getting Started with Go

## Objectives

- Understand Go's basic syntax and structure
- Learn how to set up a Go development environment
- Write your first Go program
- Work with variables, constants, and basic data types
- Implement control flow using if/else and switch statements
- Create and call functions with multiple return values

## Prerequisites

- Basic programming knowledge (from your TypeScript/Python background)
- Familiarity with command line interfaces
- A code editor installed (VS Code, GoLand, or any text editor)

## Key Concepts

Go (or Golang) is a statically typed, compiled language designed for simplicity and efficiency. Key characteristics:

- **Strong typing**: Variables have fixed types
- **Compiled**: Code is compiled to machine code for fast execution
- **Concurrency support**: Built-in goroutines and channels
- **Simple syntax**: Minimalistic and easy to read
- **Garbage collected**: Automatic memory management

## Exercises

### Exercise 00 (ex-00): Syntax Reference

Basic Go syntax examples to get you started:

```go
// Main package declaration
package main

// Import statements
import "fmt"

// Main function - entry point of the program
func main() {
    // Print to console
    fmt.Println("Hello, Go!")
    
    // Variables with type inference
    name := "Hugo"
    age := 25
    
    // Constants
    const pi = 3.14159
    
    // Basic data types
    var (
        count int     = 10
        price float64 = 19.99
        active bool   = true
        message string = "Hello"
    )
    
    // If/else control flow
    if age >= 18 {
        fmt.Println("Adult")
    } else {
        fmt.Println("Minor")
    }
    
    // Switch statement
    switch message {
    case "Hello":
        fmt.Println("Greeting received")
    case "Goodbye":
        fmt.Println("Farewell received")
    default:
        fmt.Println("Unknown message")
    }
    
    // Function with multiple return values
    result, error := divide(10, 2)
    if error != nil {
        fmt.Println("Error:", error)
    } else {
        fmt.Println("Result:", result)
    }
}

// Function definition
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, fmt.Errorf("cannot divide by zero")
    }
    return a / b, nil
}
```

### Exercise 01 (ex-01): Main Exercise

**Create a Personal Information Program**

Write a Go program that:

1. Asks the user for their name, age, and favorite programming language
2. Stores this information in appropriately typed variables
3. Uses control flow to determine if they're a "senior" (age >= 30) or "junior" developer
4. Prints a personalized message based on their language preference
5. Includes a function that calculates how many years until they reach 30 (or how many years since)

**Requirements:**
- Use proper variable naming conventions
- Include at least one function with multiple return values
- Handle edge cases (like negative ages)
- Use both if/else and switch statements

### Exercise 02 (ex-02): Advanced Challenge

**Build a Simple Calculator**

Create a calculator program that:

1. Takes two numbers and an operation (+, -, *, /) as input
2. Uses a switch statement to perform the requested operation
3. Includes a function for each operation that returns both the result and any potential errors
4. Handles division by zero gracefully
5. Prints the result in a formatted way

**Bonus:** Add support for modulus (%) and exponentiation (^) operations.

## Resources

- [Official Go Documentation](https://golang.org/doc/)
- [Go Tour](https://tour.golang.org/welcome/1)
- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go by Example](https://gobyexample.com/)

## Checklist

- [x] Complete Exercise 00 (syntax reference) - ✅ Created and tested
- [ ] Complete Exercise 01 (main exercise) - Personal Information Program
- [ ] Attempt Exercise 02 (advanced challenge) - Simple Calculator
- [ ] Review and understand all concepts
- [ ] Ask questions about anything unclear

## Setup Instructions

Since you're using **Arch Linux with fish shell and LazyVim**, follow the setup guide in:

📖 **[Arch Linux + Fish + LazyVim Setup Guide](SETUP_ARCH.md)**

This guide includes:
- Arch Linux specific Go installation
- Fish shell configuration
- LazyVim plugin setup for Go development
- Debugging and code navigation tips

## Next Steps

After completing this lesson, you'll be ready for:
- **Lesson 2**: Data Structures (arrays, slices, maps, structs)
- **Lesson 3**: Error Handling (Go's unique approach)
- **Lesson 4**: Packages and Modules (organizing your code)

**Suggested Practice:** Try rewriting some of your TypeScript/Python functions in Go to get comfortable with the syntax differences.

**LazyVim Tip:** Use `:GoTest` to run tests and `:GoDebug` to debug your Go code right from your editor!