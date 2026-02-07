package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Hello, what is your name ?")
	reader := bufio.NewReader(os.Stdin)
	name, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Input error", err)
		return
	}

	fmt.Println("What is your age ?")
	ageInput, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Input error", err)
		return
	}
	ageInput = strings.TrimSpace(ageInput)
	age, err := strconv.Atoi(ageInput)
	if err != nil {
		fmt.Println("Please enter a valid number for age", err)
		return
	}

	fmt.Println("What is your favourite programming language ?")
	programmingLanguage, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Input error", err)
		return
	}
	programmingLanguage = strings.TrimSpace(programmingLanguage)

	var experience string
	if age >= 30 {
		experience = "senior"
	} else {
		experience = "junior"
	}
	fmt.Println("You are a", experience, "developer")

	switch strings.ToLower(programmingLanguage) {
	case "python":
		fmt.Println("Excellent choice 🐍")
	case "go", "golang":
		fmt.Println("Even better 🤣")
	default:
		fmt.Println("still not too bad")
	}

	yearsResult, err := calculateYearsUntil30(age)
	if err != nil {
		fmt.Println("Error", err)
		return
	}

	fmt.Println("Your name is :", name)
	fmt.Println("Your age is :", age)
	fmt.Println("Your favourite programming language is :", programmingLanguage)
	fmt.Println("Tu as", yearsResult, "ans de difference avec 30 ans")
}

func calculateYearsUntil30(currentAge int) (int, error) {
	if currentAge < 0 {
		return 0, fmt.Errorf("age cannot be negative")
	}
	if currentAge >= 30 {
		return currentAge - 30, nil
	}
	return 30 - currentAge, nil
}
