package main

import (
	"fmt"

	"books"
)

func main() {
	for _, b := range books.GetAllBooks() {
		fmt.Println(books.BookToString(b))
	}
}
