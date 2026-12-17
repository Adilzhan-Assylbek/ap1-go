package main

import (
	"catalogapp/catalog"
	"fmt"
)

// I1. Pointer receiver
type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

// I2. Group by author
func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	result := make(map[string][]catalog.Book)

	for _, b := range books {
		result[b.Author] = append(result[b.Author], b)
	}

	return result
}

// I4. Empty finder
type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func intermediateExercises() {
	// I1
	fmt.Println("\nI1. Fix receiver")

	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))

	// I2
	fmt.Println("\nI2. Group by author")

	books := []catalog.Book{
		{Title: "Let's Go", Author: "Alex Edwards"},
		{Title: "Let's Go Further", Author: "Alex Edwards"},
		{Title: "Learning Go", Author: "Jon Bodner"},
	}

	grouped := byAuthor(books)

	for _, b := range grouped["Alex Edwards"] {
		fmt.Println(b.Title)
	}

	// I3
	fmt.Println("\nI3. Slice sharing")

	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)

	fmt.Println(nums)

	// I4
	fmt.Println("\nI4. Empty finder")

	show(emptyFinder{}, 42)
}
