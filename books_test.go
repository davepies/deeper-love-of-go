package books_test

import (
	"testing"

	"books"
)

func TestBookToString_FormatsBookInfoAsString(t *testing.T) {
	book := books.Book{
		"Sea Room",
		"Adam Nicolson",
		2,
	}

	want := "Sea Room by Adam Nicolson (copies: 2)"
	got := books.BookToString(book)

	if want != got {
		t.Fatalf("want %q, %q", want, got)
	}
}
