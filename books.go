package books

import (
	"encoding/json/v2"
	"fmt"
	"maps"
	"os"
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

func (book *Book) SetCopies(copies int) error {
	if copies < 0 {
		return fmt.Errorf("negative number of copies: %d", copies)
	}

	book.Copies = copies
	return nil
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

func (catalog Catalog) AddBook(book Book) error {
	if _, ok := catalog[book.ID]; ok {
		return fmt.Errorf("ID %q already exists", book.ID)
	}

	catalog[book.ID] = book

	return nil
}

func OpenCatalog(path string) (*Catalog, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	catalog := &Catalog{}
	err = json.UnmarshalRead(file, catalog)
	if err != nil {
		return nil, err
	}

	return catalog, nil
}

func (catalog *Catalog) Sync(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	err = json.MarshalWrite(file, catalog)
	if err != nil {
		return err
	}

	return nil
}

func (catalog *Catalog) SetCopies(ID string, copies int) error {
	book, ok := (*catalog)[ID]
	if !ok {
		return fmt.Errorf("ID %q not found", ID)
	}

	err := book.SetCopies(copies)
	if err != nil {
		return err
	}

	(*catalog)[ID] = book

	return nil
}
