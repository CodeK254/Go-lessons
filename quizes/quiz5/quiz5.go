package main

import (
	"fmt"
	"errors"
	"os"
)

func OpenFile(name string) error{
	if len(name) == 0 {
		return errors.New("File name cannot be empty")
	} else if name == "corrupt"{
		return errors.New("File is corrupt")
	}

	data, err := os.ReadFile(name)

	if err != nil {
		message := fmt.Sprintf("Unable to read from file: %s", err)
		return errors.New(message)
	}
	fmt.Println("Data: ", string(data))
	return nil
}

func main(){
	var name string = "quiz5/quiz5.go"

	err := OpenFile(name)

	if err != nil {
		fmt.Println("An error occured: ", err)
	} else {
		fmt.Println("Successfully read the file")
	}
}