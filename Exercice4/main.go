package main

import "fmt"

func granddiviseur(a, b int) int {
	if b == 0 {
		return a
	}
	return granddiviseur(b, a%b)
}

func main() {
	fmt.Println(granddiviseur(77, 45))
}
