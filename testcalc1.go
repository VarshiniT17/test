package main

import "fmt"

func main() {

	var input string
	var num float64

	var numbers []float64
	var operators []string

	fmt.Println("Enter numbers and operators (+, -, *, /)")
	// fmt.Println("Type = to calculate (BODMAS applied)")

	for {
		// fmt.Print(">> ")
		fmt.Scan(&input)

		if input == "=" {
			break
		}

		// If operator
		if input == "+" || input == "-" || input == "*" || input == "/" {
			operators = append(operators, input)
			continue
		}

		// Otherwise number
		_, err := fmt.Sscan(input, &num)
		if err != nil {
			fmt.Println("Invalid input")
			continue
		}

		numbers = append(numbers, num)
	}

	//  Solve * and /
	for i := 0; i < len(operators); {
		if operators[i] == "*" || operators[i] == "/" {

			if operators[i] == "*" {
				numbers[i] = numbers[i] * numbers[i+1]
			} else {

				if numbers[i+1] == 0 {
					fmt.Println("Cannot divide by zero")
					return
				}
				numbers[i] = numbers[i] / numbers[i+1]
			}

			// Remove used number and operator
			numbers = append(numbers[:i+1], numbers[i+2:]...)
			operators = append(operators[:i], operators[i+1:]...)

		} else {
			i++
		}
	}

	//  Solve + and -
	result := numbers[0]

	for i := 0; i < len(operators); i++ {
		switch operators[i] {
		case "+":
			result = result + numbers[i+1]
		case "-":
			result = result - numbers[i+1]
		}
	}

	fmt.Println("Final Result:", result)
}
