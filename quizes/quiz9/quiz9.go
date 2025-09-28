package main

import (
	"fmt"
)

type Book struct{
	Title string
	Author string
	Pages int
}

func (book Book) Description() {
	fmt.Printf("\n%s by %s, %d pages\n\n", book.Title, book.Author, book.Pages)
}

func main(){
	book := Book{
		Title: "Diary of the little kid",
		Author: "Titus Kariuki",
		Pages: 2010,
	}

	book.Description()
}