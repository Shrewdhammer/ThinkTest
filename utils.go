package main

import (
	"errors"
	"fmt"
)

var validProducts = func() map[string]struct{} {
	m := make(map[string]struct{})
	for _, p := range products {
		m[p.SKU] = struct{}{}
	}
	return m
}()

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
			return "", errors.New("invalid cart")
		}
	}

	return cartString, nil
}
