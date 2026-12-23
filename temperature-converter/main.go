package main

import "fmt"

func main() {
	// get user conversion choice
	var userChoice int

	// ask user for user input until a valid input
	for {
		// list supported conversions
		fmt.Println("Supported scales")
		fmt.Println("1. Celsius to Fahrenheit")
		fmt.Println("2. Fahrenheit to Celsius")
		fmt.Println("3. Quit temperature converter")

		fmt.Print("Which temperature scale do you want to convert to? ")
		_, err := fmt.Scan(&userChoice)

		// check if userChoice
		if err != nil {
			fmt.Println("Invalid input. Valid options are 1 or 2")
			fmt.Println("===========================================")
			continue
		}

		if userChoice <= 0 || userChoice > 3 {
			fmt.Println("Input out of choices range. Valid choices are 1 or 2.")
			fmt.Println("===========================================")
			continue
		}

		switch userChoice {
		case 1: // to celsius
			fmt.Print("Enter a temperature in Celsius: ")
			var c float64
			_, err := fmt.Scan(&c)

			// check if input is a valid value before conversion
			if err != nil {
				fmt.Println("Invalid value. Input a number")
				break
			}

			f := (9.0 / 5.0 * c) + 32
			fmt.Printf("%.2f°C in Fahrenheit: %.2f°F\n", c, f)
			fmt.Println("===========================================")
			
		case 2: // to fahrenheit
			fmt.Print("Enter a temperature in Fahrenheit: ")
			var f float64
			_, err := fmt.Scan(&f)

			// check if input is a valid value before conversion
			if err != nil {
				fmt.Println("Invalid value. Input a number")
				break
			}

			c := 5.0 / 9.0 * (f - 32)
			fmt.Printf("%.2f°F in Celsius: %.2f°C\n", f, c)
			fmt.Println("===========================================")
			
		case 3: // exit converter
			fmt.Println("Exiting temperature converter. Goodbye...")
			return
		}
	}
}
