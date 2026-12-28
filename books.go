package books

import (
	"fmt"
	"maps"
	"slices"
)

type Book struct {
	ID     string
	Title  string
	Author string
	Copies int
}

func (book Book) String() string {
	return fmt.Sprintf("%s by %s (copies: %d)", book.Title, book.Author, book.Copies)
}

func (book *Book) SetCopies(copies int) {
	book.Copies = copies
}

type Catalog map[string]Book

func (catalog Catalog) GetAllBooks() []Book {
	// maps.Values returns an iterator. It is like a "lazy" slice,
	// as in: it doesn't actually produce any elements until asked (e.g.: range over)
	// or use slices.Collect
	return slices.Collect(maps.Values(catalog))
}

func (catalog Catalog) GetBook(ID string) (Book, bool) {
	// this only works for assignments or initializations, so we can't return it directly
	book, ok := catalog[ID]

	return book, ok
}

func (catalog Catalog) AddBook(book Book) {
	catalog[book.ID] = book
}

func GetCatalog() Catalog {
	return Catalog{
		"abc1": {
			ID:     "abc1",
			Title:  "In the Company of Cheerful Ladies",
			Author: "Alexander McCall Smith",
			Copies: 1,
		},
		"abc2": {
			ID:     "abc2",
			Title:  "White Heat",
			Author: "Dominic Sandbrook",
			Copies: 2,
		},
	}
}
