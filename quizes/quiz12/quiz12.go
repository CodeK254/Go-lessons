package main

import (
	"fmt"
	"errors"
	"encoding/json"
)

type Book struct{
	Title string `json:"title"`
	Author string `json:"author"`
	Pages int `json:"pages"`
}

func JSONToBooks(data string) ([]Book, error){
	var books []Book
	err := json.Unmarshal([]byte(data), &books)
	if err != nil {
		return []Book{}, errors.New("An error occured while encoding to JSON")
	}
	return books, nil
}

func main(){
	books := `[{"title": "A happy day", "author": "Code Karma", "pages": 1050}, {"title": "A dog's day", "author": "Titus Kariuki", "pages": 650}]`

	data, err := JSONToBooks(books)

	if err != nil {
		fmt.Println("An error occured: ", err)
		return
	}

	for index, book := range data {
		fmt.Printf("\n%d: %s by %s with %d pages\n\n", (index + 1), book.Title, book.Author, book.Pages)
	}
}