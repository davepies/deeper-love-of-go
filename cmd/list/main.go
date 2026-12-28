package main

import (
	"fmt"

	"books"
)

func main() {
	catalog := books.GetCatalog()
	for _, b := range catalog.GetAllBooks() {
		fmt.Println(b)
	}
}
