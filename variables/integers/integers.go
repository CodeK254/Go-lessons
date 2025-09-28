package main

import ("fmt")

func main(){
	var first_number int = 23
	var second_number int = 24

	third_number := first_number + second_number

	var forth_number float32 = float32(third_number)

	fmt.Printf("The third number in floating points is: %.2f", forth_number)
}