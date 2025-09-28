package main

import ("fmt")

func main(){
	fruits := [...]string{"Mango", "Apple", "Banana", "Cherry"}

	fmt.Printf("The list of fruits are: %v\n", fruits)

	fruits[3] = "Watermelon"

	fmt.Printf("The list of fruits are: %v\n", fruits)
}