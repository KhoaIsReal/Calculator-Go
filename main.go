package main

import "fmt"

func calculator(a float32, b float32, op string) float32 {
	switch op {
	case "+":
		return a + b
	case "-":
		return a - b
	case "*":
		return a * b
	case "/":
		if b != 0 {
			return a / b
		}
		fmt.Println("Error: Division by zero")
		return 0
	default:
		fmt.Println("Error: Unknown operation")
		return 0
	}
}

func main() {
	var a, b float32
	var op string

	fmt.Print("Enter first number: ")
	fmt.Scan(&a)
	fmt.Print("Enter second number: ")
	fmt.Scan(&b)
	fmt.Print("Enter operation (+, -, *, /): ")
	fmt.Scan(&op)

	result := calculator(a, b, op)
	fmt.Printf("Result: %.2f\n", result)
}
