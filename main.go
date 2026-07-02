package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	cartString, err := ValidateCart(args)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(cartString)
}
