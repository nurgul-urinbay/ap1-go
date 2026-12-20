package main

import "fmt"

type Member struct {
	ID    int
	Name  string
	Email string
}

func main() {
	m1 := Member{
		ID:    1,
		Name:  "Nurgul",
		Email: "nurgul@gmail.ru",
	}

	var m2 Member
	fmt.Printf("%+v\n", m2)
	m2.ID = 2
	m2.Name = "Daniyar"
	m2.Email = "d@mail.kz"
	fmt.Printf("%+v\n%+v\n", m1, m2)
}
