package main

import (
	"fmt"
	"loanapp/loan"
)

func main() {
	defer fmt.Println("deffered message")

	periods := []int{3, 45, -4}
	for i, month := range periods {
		ok, msg := loan.ValidatePeriod(month)
		fmt.Printf("%d) %3d months -> valid=%t (%s)\n", i+1, month, ok, msg)
	}
	client := "mother"
	switch client {
	case "student":
		fmt.Println("limit: 3 months")
	case "mother":
		fmt.Println("limit: 6 months")
	default:
		fmt.Println("limit: 12 months")
	}
}
