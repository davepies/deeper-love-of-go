package main

import (
	"fmt"
	"os"
	"strconv"

	"books"
)

const catalogFilePath = "testdata/catalog.json"

func main() {
	// we need to args
	if len(os.Args) != 3 {
		fmt.Println("usage: copies <BOOKD ID> <NUMBER OF COPIES>")
		return
	}

	catalog, err := books.OpenCatalog(catalogFilePath)
	if err != nil {
		fmt.Printf("opening catalog: %v\n", err)
	}

	ID := os.Args[1]
	copies, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println("provide an integer for <COPIES>")
		return
	}

	err = catalog.SetCopies(ID, copies)
	if err != nil {
		fmt.Printf("updating book: %v\n", err)
		return
	}

	err = catalog.Sync("testdata/catalog")
	if err != nil {
		fmt.Printf("writing catalog: %v\n", err)
		return
	}

	fmt.Printf("Updated book %s to %d copies\n", ID, copies)
}
