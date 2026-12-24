package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// start scanner
	scanner := bufio.NewScanner(os.Stdin)

	for {
		// list supported conversions
		fmt.Println("Supported scales")
		fmt.Println("1. Celsius to Fahrenheit")
		fmt.Println("2. Fahrenheit to Celsius")
		fmt.Println("3. Quit temperature converter")

		fmt.Print("Which temperature scale do you want to convert to? ")
		// get user conversion choice
		if !scanner.Scan() {
			fmt.Println("Failed to read input. Exiting...")
			return
		}
		input := strings.TrimSpace(scanner.Text())

		// convert user choice input from string to integer
		userChoice, err := strconv.Atoi(input)

		// check if userChoice is valid after conversion (it is an integer)
		if err != nil {
			fmt.Println("Invalid input. Valid options are 1, 2 and 3")
			fmt.Println("===========================================")
			continue
		}

		// check if userChoice is within the range 1 - 3
		if userChoice <= 0 || userChoice > 3 {
			fmt.Println("Input out of choices range. Valid choices are 1, 2 and 3.")
			fmt.Println("===========================================")
			continue
		}

		// run converter if user choice is valid and with in range
		switch userChoice {
		case 1: // from celsius
			fmt.Print("Enter a temperature in Celsius: ")

			if !scanner.Scan() {
				fmt.Println("Failed to read input. Exiting...")
				return
			}

			t := strings.TrimSpace(scanner.Text())
			c, err := strconv.ParseFloat(t, 64)

			// check if input is a valid value before conversion
			if err != nil {
				fmt.Println("Invalid value. Input a number")
				continue
			}

			result := celsiusToFahrenheit(c)

			fmt.Printf("%.2f°C in Fahrenheit: %.2f°F\n", c, result)
			fmt.Println("===========================================")

		case 2: // from fahrenheit
			fmt.Print("Enter a temperature in Fahrenheit: ")

			if !scanner.Scan() {
				fmt.Println("Failed to read input. Exiting...")
				return
			}

			t := strings.TrimSpace(scanner.Text())
			f, err := strconv.ParseFloat(t, 64)

			// check if input is a valid value before conversion
			if err != nil {
				fmt.Println("Invalid value. Input a number")
				continue
			}

			result := fahrenheitToCelsius(f)

			fmt.Printf("%.2f°F in Celsius: %.2f°C\n", f, result)
			fmt.Println("===========================================")
		case 3: // exit converter
			fmt.Println("Exiting temperature converter. Goodbye...")
			return
		}
	}
}

// from celsius
func celsiusToFahrenheit(c float64) float64 {
	return (9.0 / 5.0 * c) + 32
}

// from fahrenheit
func fahrenheitToCelsius(f float64) float64 {
	return 5.0 / 9.0 * (f - 32)
}
