package main

import (
	"fmt"
	"encoding/json"
)

func SafeDecode(data string) error{
	var dummy interface{}
	err := json.Unmarshal([]byte(data), &dummy)

	if err != nil{
		return fmt.Errorf("Failed to unmarshal: %v", err)
	}
	fmt.Println("Decoded successfully")
	return nil
}

func main(){
	book := `{"title": "A happy day", "author": "Code Karma", "pages": 1050}`

	err := SafeDecode(book)

	if err != nil {
		panic(err)
	}
}