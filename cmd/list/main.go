package main

import (
	"fmt"

	"books"
)

func main() {
	catalog, err := books.OpenCatalog("testdata/catalog.json")
	if err != nil {
		fmt.Printf("opening catalog: %v\n", err)
		return
	}

	for _, b := range catalog.GetAllBooks() {
		fmt.Println(b)
	}
}
