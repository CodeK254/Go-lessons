package main

import "fmt"

func main() {
	var score int = 107

	if score >= 70 && score <= 100 {
		fmt.Println("Hi genius, you have scored an A, Congrats!!!")
	} else if score >= 60 && score < 70 {
		fmt.Println("Hi scholar, you scored a B.")
	} else if score >= 50 && score < 60 {
		fmt.Println("Hi student, you scored a C.")
	} else if score >= 40 && score < 50 {
		fmt.Println("Hi slow person, you scored a D.")
	} else if(score >= 0 && score < 40){
		fmt.Println("Hi dummy, you scored and E!")
	} else {
		fmt.Println("Invalid input. Kindly use a positive integer that's <= 100")
	}
}
