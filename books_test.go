package books_test

import (
	"cmp"
	"slices"
	"testing"

	"books"
)

func getTestCatalog() books.Catalog {
	return books.Catalog{
		"abc": {
			ID:     "abc",
			Title:  "In the Company of Cheerful Ladies",
			Author: "Alexander McCall Smith",
			Copies: 1,
		},
		"xyz": {
			ID:     "xyz",
			Title:  "White Heat",
			Author: "Dominic Sandbrook",
			Copies: 2,
		},
	}
}

func assertTestBooks(t *testing.T, got []books.Book) {
	t.Helper()
	want := []books.Book{
		{
			ID:     "abc",
			Title:  "In the Company of Cheerful Ladies",
			Author: "Alexander McCall Smith",
			Copies: 1,
		},
		{
			ID:     "xyz",
			Title:  "White Heat",
			Author: "Dominic Sandbrook",
			Copies: 2,
		},
	}

	slices.SortFunc(got, func(a, b books.Book) int {
		return cmp.Compare(a.Author, b.Author)
	})

	if !slices.Equal(want, got) {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}

func TestBookToString_FormatsBookInfoAsString(t *testing.T) {
	t.Parallel()
	book := books.Book{
		"abc",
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
	bookList := catalog.GetAllBooks()

	assertTestBooks(t, bookList)
}

func TestOpenCatalog_ReadsSameDataWrittenBySync(t *testing.T) {
	t.Parallel()

	// the tempdir is cleaned up after the test, so we can be sure
	path := t.TempDir() + "/catalog"
	catalog := getTestCatalog()
	err := catalog.Sync(path)
	if err != nil {
		t.Fatal(err)
	}

	newCatalog, err := books.OpenCatalog(path)
	if err != nil {
		t.Fatal(err)
	}
	bookList := newCatalog.GetAllBooks()

	assertTestBooks(t, bookList)
}

func TestGetBook_FindsBookInCatalogByID(t *testing.T) {
	t.Parallel()
	catalog := getTestCatalog()
	want := books.Book{
		ID:     "abc",
		Title:  "In the Company of Cheerful Ladies",
		Author: "Alexander McCall Smith",
		Copies: 1,
	}
	got, ok := catalog.GetBook("abc")

	if !ok {
		t.Fatalf("book not found")
	}

	if want != got {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}

func TestAddBook_AddsGivenBookToCatalog(t *testing.T) {
	t.Parallel()
	catalog := getTestCatalog()
	newBook := books.Book{
		ID:     "def",
		Title:  "The Deeper Love of Go",
		Author: "John Arundel",
		Copies: 3,
	}

	if _, ok := catalog.GetBook(newBook.ID); ok {
		t.Fatal("book already present")
	}

	err := catalog.AddBook(newBook)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := catalog.GetBook(newBook.ID); !ok {
		t.Fatal("added book not found")
	}
}

func TestAddBook_ReturnsErrorIfIDExists(t *testing.T) {
	t.Parallel()
	catalog := getTestCatalog()
	existingBook := getTestCatalog().GetAllBooks()[0]

	err := catalog.AddBook(existingBook)
	if err == nil {
		t.Fatal("want error for duplicate ID, got nil")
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

func TestSetCopies_OnCatalogModifiesSpecifiedBook(t *testing.T) {
	t.Parallel()

	catalog := getTestCatalog()
	book, ok := catalog.GetBook("abc")
	if !ok {
		t.Fatal("book not found")
	}

	nextCopies := book.Copies + 1
	err := catalog.SetCopies(book.ID, nextCopies)
	if err != nil {
		t.Fatal(err)
	}

	book, ok = catalog.GetBook("abc")
	if !ok {
		t.Fatal("Book not found")
	}

	if book.Copies != nextCopies {
		t.Fatalf("want %d copies, got %d", nextCopies, book.Copies)
	}
}
