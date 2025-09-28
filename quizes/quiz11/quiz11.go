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

func BooksToJSON(books []Book) (string, error){
	data, err := json.Marshal(books)
	if err != nil {
		return "", errors.New("An error occured while encoding to JSON")
	}
	return string(data), nil
}

func main(){
	books := []Book{
		{
			Title: "A happy day",
			Author: "Code Karma",
			Pages: 1050,
		},
		{
			Title: "A dog's day",
			Author: "Titus Kariuki",
			Pages: 650,
		},
	}

	data, err := BooksToJSON(books)

	if err != nil {
		fmt.Println("An error occured: ", err)
		return
	}

	fmt.Println("Result value is: ", data)
}