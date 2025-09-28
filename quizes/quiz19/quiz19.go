package main

import (
	"fmt"
	"errors"
	"encoding/json"
)

func MapToJSON(m map[string]string) (string, error){
	data, err := json.Marshal(m)

	if err != nil {
		return "", errors.New("Failed to encode to string")
	}
	return string(data), nil
}

func main(){
	performance := map[string]string{
		"name": "Titus Kariuki",
		"year": "4th",
		"course": "BSc. Computer Scrience",
		"score": "Second Class Honors",
		"division": "Upper",
	}

	data, err := MapToJSON(performance)

	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	fmt.Println("Performance: ", data)
}