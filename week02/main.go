package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found: ", id)
		return
	}
	if err != nil {
		fmt.Println("error: ", err)
		return
	}
	fmt.Println("found: ", b)
}

type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{ID: id, Title: "Test Book", Author: "Nobody", Year: 2000}, nil
}

type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) { s.titles = append(s.titles, t) }

func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	res := make(map[string][]catalog.Book)
	for _, b := range books {
		res[b.Author] = append(res[b.Author], b)
	}
	return res
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

type SliceCatalog struct{ books []catalog.Book }

func (s *SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, b := range s.books {
		if b.ID == id {
			return b, nil
		}
	}
	return catalog.Book{}, fmt.Errorf("find %d: %w", id, catalog.ErrNotFound)
}

func main() {
	c := catalog.New()
	books := []catalog.Book{
		{ID: 1, Title: "The GO Prog lang", Author: "Me", Year: 2015},
		{ID: 2, Title: "Lets Go", Author: "She", Year: 2012},
		{ID: 1, Title: "Duplicate book", Author: "Smone", Year: 2020},
	}
	perYear := make(map[int]int)

	for _, b := range books {
		perYear[b.Year]++
	}

	fmt.Println(perYear[2022])
	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("error: ", err)
		}
	}
	fmt.Println("books in catalog: ", c.Len())
	for i, b := range c.All() {
		fmt.Println(i+1, b)
	}
	show(c, 2)
	show(c, 42)
	_, err := c.FindByID(42)
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))
	show(fakeFinder{}, 7)
}
