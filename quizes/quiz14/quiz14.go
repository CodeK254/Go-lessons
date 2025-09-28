package main

import (
	"fmt"
)

type ValidationError struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func (err *ValidationError) Error() string {
	return fmt.Sprintf("An error caught: %d - %v", err.Code, err.Message)
}

func riskyOperation(success bool) error {
	if success == false {
		return &ValidationError{
			Code:    404,
			Message: "Error: Data not found",
		}
	}
	return nil
}

func main() {
	err := riskyOperation(true)

	if err != nil {
		fmt.Println("Failed: ", err)
		return
	}

	fmt.Println("The operation completed successfully")
}
