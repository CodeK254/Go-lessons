package main

import (
	"fmt"
	"errors"
)

func Max(nums ...int) (int, error){
	if len(nums) == 0 {
		return 0, errors.New("Empty Slice")
	}
	var max int = nums[0]
	for _, num := range nums {
		if(num > max){
			max = num
		}
	}
	return max, nil
}

func main(){
	max, err := Max(10, 6, 76, 81, 9, 34, 5, 101, 3, 2)

	if err != nil {
		fmt.Println("Failed: ", err)
		return
	}

	fmt.Println("The max number in the slice is: ", max)
}