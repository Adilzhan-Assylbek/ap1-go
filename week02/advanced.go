package main

import (
	"catalogapp/catalog"
	"fmt"
)

// A4. Second implementation
type SliceCatalog struct {
	books []catalog.Book
}

func (s *SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, b := range s.books {
		if b.ID == id {
			return b, nil
		}
	}

	return catalog.Book{}, catalog.ErrNotFound
}

var _ catalog.Finder = (*SliceCatalog)(nil)

func advancedExercises() {
	c := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "Learning Go", Author: "Jon Bodner", Year: 2024},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Python Basics", Author: "John", Year: 2023},
	}

	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("error:", err)
		}
	}

	// A1
	fmt.Println("\nA1. Rename")

	if err := c.Rename(1, "Advanced Go"); err != nil {
		fmt.Println("error:", err)
	}

	show(c, 1)

	// A2
	fmt.Println("\nA2. Search")

	for _, b := range c.Search("GO") {
		fmt.Println(b)
	}

	// A3
	fmt.Println("\nA3. Remove")

	if err := c.Remove(2); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("Books remaining:", c.Len())
	show(c, 2)
	show(c, 3)

	// A4
	fmt.Println("\nA4. Slice catalog")

	sc := &SliceCatalog{books: books}
	show(sc, 3)
	show(sc, 42)
}
