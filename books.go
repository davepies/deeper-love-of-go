package books

import "fmt"

type Book struct {
	ID     string
	Title  string
	Author string
	Copies int
}

func BookToString(b Book) string {
	return fmt.Sprintf("%s by %s (copies: %d)", b.Title, b.Author, b.Copies)
}

var catalog = []Book{
	{
		ID:     "abc1",
		Title:  "In the Company of Cheerful Ladies",
		Author: "Alexander McCall Smith",
		Copies: 1,
	},
	{
		ID:     "abc2",
		Title:  "White Heat",
		Author: "Dominic Sandbrook",
		Copies: 2,
	},
}

func GetAllBooks() []Book {
	return catalog
}

func GetBook(ID string) (Book, bool) {
	for _, book := range catalog {
		if book.ID == ID {
			return book, true
		}
	}
	return Book{}, false
}
