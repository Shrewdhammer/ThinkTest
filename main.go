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

	cart := Cart{Items: map[string]int{}}
	cart.ScanItems(cartString)

	fmt.Printf("Total price is: %d\n", cart.GetTotalPrice())
}
