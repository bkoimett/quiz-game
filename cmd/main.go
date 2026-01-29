package main

import (
	"fmt"
	"strings"
)

func main() {
	var name string
	var answer string

	fmt.Println("Welcome to my Quiz Game: \nPlease Enter Your Name")
	fmt.Scan(&name)

	fmt.Printf("Welcome %v, to the quiz\n", name)

	fmt.Println("1.What is the capital city of Kenya?")
	fmt.Scan(&answer)

	ans := strings.ToLower(answer)
	if ans == "nairobi" {
		fmt.Println("Correct!!")
	} else {
		fmt.Println("Wrong!")
	}

}
