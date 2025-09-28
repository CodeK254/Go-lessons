package main

import (
	"fmt"
)

func Reverse(nums []int) []int {
	revNum := make([]int, len(nums), cap(nums))

	for index, val := range nums {
		value := index + 1
		revNum[len(revNum)-value] = val
	}

	return revNum
}

func main() {
	nums := []int{10, 2, 3, 67, 2}
	reverse := Reverse(nums)

	fmt.Println("Reversed number is: ", reverse)
}
