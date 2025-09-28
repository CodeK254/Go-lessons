package main

import ("fmt")

func main(){
	/// Multiple variable declarations
	var a, b, c, d int = 1, 2, 3, 4
	var(
		e int = 5
		f string = "Hey"
		g = 'a'
	)

	// Declaring multiple constant
	const IDNO int = 38899426
	const(
		PARENTS string = "Grace Wanjiru and Peter Kinyanjui"
		SIBBLING_COUNT int = 6
	)

	fmt.Printf("Values a: %2d, b: %2d, c: %2d, d: %2d\n", a, b, c, d)
	fmt.Printf("Values e: %2d, f: %2s, g: %2c\n", e, f, g)
}