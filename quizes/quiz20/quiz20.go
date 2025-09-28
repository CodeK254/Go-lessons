package main

import (
	"fmt"
	"encoding/json"
)

func JSONToMap(data string) (map[string]int, error){
	var value map[string]int
	err := json.Unmarshal([]byte(data), &value)

	if err != nil {
		return nil, fmt.Errorf("Failed to decode input: %v", err)
	}

	return value, nil
}

func main(){
	encoded := `{"english": 87, "swahili": 65, "physics": 91, "mathematics": 98}`

	data, err := JSONToMap(encoded)

	if err != nil {
		panic(err)
	}

	fmt.Println("Mapped data is: ", data)
}