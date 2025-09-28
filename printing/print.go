package main

import ("fmt")

func main(){
	var name string = "Titus Kariuki Kinyanjui"
	age := 24
	var score float64 = 71.568545
	married := false

	fmt.Printf("My name is: %s.\n", name)
	fmt.Printf("I am %d years old.\n", age)
	fmt.Printf("I scored %.6f in KCSE.\n", score)
	if(married == false){
		fmt.Printf("I am not married.\n")
	} else {
		fmt.Printf("I am married.\n")
	}
	fmt.Printf("My name is: %5s.\n", name) // Nothing's changed
	fmt.Printf("I am %5d years old.\n", age) // Changed Visible
	fmt.Printf("I scored %5.6f in KCSE.\n", score) // Nothing's changed
}