package main

import "fmt"

func main() {
	// get user conversion choice
	var userChoice int

	// list supported conversions
	fmt.Println("Supported scales")
	fmt.Println("1. Celsius to Fahrenheit")
	fmt.Println("2. Fahrenheit to Celsius")

	fmt.Print("Which temperature scale do you want to convert to? ")
	fmt.Scan(&userChoice)

	switch userChoice {
	default: // error for unsupported inputs
		fmt.Println("Invalid choice. Valid options are 1 or 2.")
	case 1: // to celsius
		fmt.Print("Enter a temperature in Celsius: ")
		var c float64
		fmt.Scan(&c)
		f := (9.0 / 5.0 * c) + 32
		fmt.Printf("%.2f°C in Fahrenheit: %.2f°F\n", c, f)
	case 2: // to fahrenheit
		fmt.Print("Enter a temperature in Fahrenheit: ")
		var f float64
		fmt.Scan(&f)
		c := 5.0 / 9.0 * (f - 32)
		fmt.Printf("%.2f°F in Celsius: %.2f°C\n", f, c)
	}
}
