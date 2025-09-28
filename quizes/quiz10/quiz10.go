package main

import (
	"fmt"
	"errors"
)

func SquareRoot(n int) (float64, error){
	if n < 0 {
		fmt.Println("Error: Negative input is not allowed")
		return 0.0, errors.New("Negative input error")
	}
	return float64(n / 2), nil
}

func main(){
	result, err := SquareRoot(-64)

	if err != nil {
		fmt.Println("Error calculating squareroot")
		return
	}

	fmt.Println("The value is: ", result)
}