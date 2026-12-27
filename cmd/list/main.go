package main

import (
	"fmt"

	"books"
)

func main() {
	catalog := books.GetCatalog()
	for _, b := range books.GetAllBooks(catalog) {
		fmt.Println(books.BookToString(b))
	}
}
