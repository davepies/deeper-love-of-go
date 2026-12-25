package books_test

import (
	"slices"
	"testing"

	"books"
)

func TestBookToString_FormatsBookInfoAsString(t *testing.T) {
	t.Parallel()
	book := books.Book{
		"abc1",
		"Sea Room",
		"Adam Nicolson",
		2,
	}

	want := "Sea Room by Adam Nicolson (copies: 2)"
	got := books.BookToString(book)

	if want != got {
		t.Fatalf("want %q, got %q", want, got)
	}
}

func TestGetAllBooks_ReturnsAllBooks(t *testing.T) {
	t.Parallel()
	want := []books.Book{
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
	got := books.GetAllBooks()

	if !slices.Equal(want, got) {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}

func TestGetBook_FindsBookInCatalogByID(t *testing.T) {
	t.Parallel()
	want := books.Book{
		ID:     "abc1",
		Title:  "In the Company of Cheerful Ladies",
		Author: "Alexander McCall Smith",
		Copies: 1,
	}
	got, ok := books.GetBook("abc1")

	if !ok {
		t.Fatalf("book not found")
	}

	if want != got {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}

func TestGetBook_ReturnsFalseWhenBookNotFound(t *testing.T) {
	t.Parallel()
	_, ok := books.GetBook("does-not-exist")

	if ok {
		t.Fatal("want false for nonexisting ID, got true")
	}
}
