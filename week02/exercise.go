package main

import (
	"catalogapp/catalog"
	"fmt"
)

type Member struct {
	ID    int
	Name  string
	Email string
}

func basicExercises() {
	// B1. Struct
	fmt.Println("\nB1. Struct")

	m1 := Member{
		ID:    1,
		Name:  "Adilzhan",
		Email: "adilzhan@example.com",
	}

	var m2 Member
	m2.ID = 2
	m2.Name = "Daniyar"
	m2.Email = "daniyar@example.com"

	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)

	// B2. Length and capacity
	fmt.Println("\nB2. Length and capacity")

	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)

	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))

	// B3. Missing or zero
	fmt.Println("\nB3. Missing or zero")

	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]

		if !ok {
			fmt.Println(name, "no such student")
		} else if score == 0 {
			fmt.Println(name, "score 0 (present)")
		} else {
			fmt.Println(name, "score", score)
		}
	}

	// B4. Count by year
	fmt.Println("\nB4. Count by year")

	books := []catalog.Book{
		{ID: 1, Title: "Let's Go", Year: 2022},
		{ID: 2, Title: "Learning Go", Year: 2024},
		{ID: 3, Title: "Let's Go Further", Year: 2022},
	}

	counts := make(map[int]int)

	for _, b := range books {
		counts[b.Year]++
	}

	fmt.Println("Books from 2022:", counts[2022])
}
