package main

import "fmt"

func compterLettres(texte string) int {
	i := 0
	for _, c := range texte {
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			i++
		}
	}
	return i
}

func main() {
	test1 := "callofduty"
	test2 := "valorant"
	test3 := "minecraft"

	fmt.Printf("Test 1 : %q → %d return\n", test1, compterLettres(test1))
	fmt.Printf("Test 2 : %q → %d return\n", test2, compterLettres(test2))
	fmt.Printf("Test 3 : %q → %d return\n", test3, compterLettres(test3))
}
