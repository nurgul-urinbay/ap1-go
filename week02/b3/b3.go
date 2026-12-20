package main

import "fmt"

func main() {
	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	names := []string{"daniyar", "aigerim", "timur"}

	for _, name := range names {
		score, ok := scores[name]

		if !ok {
			fmt.Println("no such student")
		} else if score == 0 {
			fmt.Println("score 0, present")
		} else {
			fmt.Println("score", score)
		}
	}
}
