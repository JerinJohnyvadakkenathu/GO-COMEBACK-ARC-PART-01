package main

import "fmt"

func main() {
	choise := 0
	calc1 := 0
	calc2 := 0
	result := 0
	fmt.Println("Welcome to recovery arc, 1 for Addition 2 for subtraction 3 for multi and 4 for division")

	fmt.Scanln(&choise)
	fmt.Println("Thank you Now enter two values you wants to calculate")

	fmt.Scanln(&calc1)
	fmt.Scanln(&calc2)

	switch choise {
	case 1:
		result = Add(calc1, calc2)
	case 2:
		result = Sub(calc1, calc2)
	case 3:
		result = Multi(calc1, calc2)
	case 4:
		res, err := Div(calc1, calc2)
		if err != nil {
			fmt.Println(err)
			return
		}
		result = res
	default:
		fmt.Println("Invalid choice")
		return
	}
	fmt.Printf("Here is your result %d", result)

}

func Add(a, b int) int {
	c := a + b
	return c
}

func Sub(a, b int) int {
	c := a - b
	return c
}

func Multi(a, b int) int {
	c := a * b
	return c
}

func Div(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("Can't divide with 0")
	}
	c := a / b
	return c, nil
}
