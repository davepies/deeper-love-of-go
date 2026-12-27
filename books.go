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

func BookToString(b Book) string {
	return fmt.Sprintf("%s by %s (copies: %d)", b.Title, b.Author, b.Copies)
}

func GetAllBooks(catalog map[string]Book) []Book {
	// maps.Values returns an iterator. It is like a "lazy" slice,
	// as in: it doesn't actually produce any elements until asked (e.g.: range over)
	// or use slices.Collect
	return slices.Collect(maps.Values(catalog))
}

func GetBook(catalog map[string]Book, ID string) (Book, bool) {
	// this only works for assignments or initializations, so we can't return it directly
	book, ok := catalog[ID]

	return book, ok
}

func AddBook(catalog map[string]Book, book Book) {
	catalog[book.ID] = book
}

func GetCatalog() map[string]Book {
	return map[string]Book{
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
