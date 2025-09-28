package main

import (
	"fmt"
)

func CountWords(s string) int{
	count := 0
	for _, ch := range s {
		if ch == ' ' {
			count += 1
		}
	}
	return count + 1
}

func main(){
	sentense := "Hello, My name is Barney Stinson"

	var count int = CountWords(sentense)

	fmt.Printf("\nThe count of \"%s\" is: %d\n\n", sentense, count)
}