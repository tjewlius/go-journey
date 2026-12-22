package main

import "fmt"

func main() {
	var c float64

	fmt.Print("Enter a temperature in Celcius: ")

	fmt.Scan(&c)

	f := (9.0 / 5.0 * c) + 32

	fmt.Printf("%.2f°C in Fahrenheit: %.2f°F\n", c, f)
}
