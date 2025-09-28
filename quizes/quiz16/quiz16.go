package main

import (
	"fmt"
	// "encoding/json"
)

type Book struct{
	Title string `json:"title"`
	Author string `json:"author"`
	Pages int `json:"pages"`
}

func (b Book) FormatBook() {
	fmt.Printf("\nTitle: %s\nAuthor: %s\nPages: %d\n\n", b.Title, b.Author, b.Pages)
}

func main(){
	book := Book{
		Title: "Diary of the little kid",
		Author: "Titus Kariuki",
		Pages: 2010,
	}

	book.FormatBook()
}
