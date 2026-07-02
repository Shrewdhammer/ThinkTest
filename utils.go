package main

import (
	"errors"
	"fmt"
)

var validProducts = map[string]struct{}{
	"A": {},
	"B": {},
	"C": {},
	"D": {},
}

func ValidateCart(cart []string) (string, error) {

	if len(cart) == 0 {
		fmt.Println("No arguments provided")
		return "", errors.New("cart missing")
	}

	cartString := cart[0]

	if cartString == "" {
		return "", errors.New("cart empty")
	}

	for _, r := range cartString {
		letter := string(r)
		if _, ok := validProducts[letter]; !ok {
			fmt.Printf("invalid argument: %s\n", letter)
			return "", errors.New("invalid cart")
		}
	}

	return cartString, nil
}
