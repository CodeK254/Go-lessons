package main

import (
	"fmt"
	"errors"
	"encoding/json"
)

func PrettyPrintJSON(v interface{}) error{
	data, err := json.Marshal(v)
	
	if err != nil {
		return errors.New("Failed to encode to JSON")
	}

	fmt.Println(string(data))
	return nil
}

func main(){
	var data interface{} = []interface{}{
		map[string]interface{}{"name": "Titus", "age": 24},
		map[string]interface{}{"name": "Evalyne", "age": 20},
		map[string]interface{}{"name": "Dennis", "age": 25},
	}

	PrettyPrintJSON(data)
}