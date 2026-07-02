package main

import (
	"errors"
)

var Valid = map[string]struct{}{
	"A": {},
	"B": {},
	"C": {},
	"D": {},
}

func ScanCart(cart []string) (string, error) {
	return "", errors.New("Not implemented")
}
