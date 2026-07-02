package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	cart, err := ScanCart(args)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(cart)
}
