package books_test

import (
	"cmp"
	"slices"
	"testing"

	"books"
)

func getTestCatalog() books.Catalog {
	return books.Catalog{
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

func TestBookToString_FormatsBookInfoAsString(t *testing.T) {
	t.Parallel()
	book := books.Book{
		"abc1",
		"Sea Room",
		"Adam Nicolson",
		2,
	}

	want := "Sea Room by Adam Nicolson (copies: 2)"
	got := book.String()

	if want != got {
		t.Fatalf("want %q, got %q", want, got)
	}
}

func TestGetAllBooks_ReturnsAllBooks(t *testing.T) {
	t.Parallel()
	catalog := getTestCatalog()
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
	got := catalog.GetAllBooks()

	slices.SortFunc(got, func(a, b books.Book) int {
		return cmp.Compare(a.Author, b.Author)
	})

	if !slices.Equal(want, got) {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}

func TestGetBook_FindsBookInCatalogByID(t *testing.T) {
	t.Parallel()
	catalog := getTestCatalog()
	want := books.Book{
		ID:     "abc1",
		Title:  "In the Company of Cheerful Ladies",
		Author: "Alexander McCall Smith",
		Copies: 1,
	}
	got, ok := catalog.GetBook("abc1")

	if !ok {
		t.Fatalf("book not found")
	}

	if want != got {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}

func TestGetBook_ReturnsFalseWhenBookNotFound(t *testing.T) {
	t.Parallel()
	_, ok := books.GetCatalog().GetBook("does-not-exist")

	if ok {
		t.Fatal("want false for nonexisting ID, got true")
	}
}

func TestAddBook_AddsGivenBookToCatalog(t *testing.T) {
	t.Parallel()
	catalog := getTestCatalog()
	newBook := books.Book{
		ID:     "abc3",
		Title:  "The Deeper Love of Go",
		Author: "John Arundel",
		Copies: 3,
	}

	if _, ok := catalog.GetBook(newBook.ID); ok {
		t.Fatal("book already present")
	}

	catalog.AddBook(newBook)

	if _, ok := catalog.GetBook(newBook.ID); !ok {
		t.Fatal("added book not found")
	}
}

func TestSetCopies_SetsNumbersOfCopiesToGivenValues(t *testing.T) {
	t.Parallel()
	book := books.Book{
		Copies: 5,
	}
	book.SetCopies(12)
	if book.Copies != 12 {
		t.Fatalf("want 12 copies, got %d", book.Copies)
	}
}
