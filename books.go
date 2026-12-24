package books

import "fmt"

type Book struct {
	Title  string
	Author string
	Copies int
}

func BookToString(b Book) string {
	return fmt.Sprintf("%s by %s (copies: %d)", b.Title, b.Author, b.Copies)
}
