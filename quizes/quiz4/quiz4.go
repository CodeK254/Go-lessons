package main

import (
	"fmt"
	"encoding/json"
	"errors"
)

type Book struct{
	Title string `json:"title"`
	Author string `json:"author"`
	Pages int `json:"pages"`
}

func FromJSON(data string) (Book, error) {
	var book Book
	err := json.Unmarshal([]byte(data), &book)

	if err != nil{
		return book, errors.New("An error encountered unmarshalling JSON")
	}
	return book, nil
}

func main(){
	book := `{"title": "The last Air Bender", "author": "Johnson Mwakazi", "pages":1275}`

	data, err := FromJSON(book)

	if err != nil {
		panic(err)
	}

	fmt.Printf("\nBook is: %s by %s with %d pages\n\n", data.Title, data.Author, data.Pages)
}