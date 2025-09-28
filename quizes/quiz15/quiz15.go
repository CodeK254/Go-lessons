package main

import (
	"fmt"
)

func IsEven(n int) bool{
	return n % 2 == 0
}

func main(){
	var isEven bool = IsEven(14)

	fmt.Printf("\nIs %d even: %v\n\n", 14, isEven)
}