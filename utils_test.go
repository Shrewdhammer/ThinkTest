package main

import (
	"errors"
	"testing"
)

func Test_ValidateCart(t *testing.T) {
	tests := []struct {
		name string
		cart []string
		want string
		err  error
	}{
		{
			name: "Valid cart",
			cart: []string{"ABCCDB"},
			want: "ABCCDB",
			err:  nil,
		},
		{
			name: "Missing cart argument",
			cart: []string{},
			want: "",
			err:  errors.New("cart missing"),
		},
		{
			name: "Empty cart",
			cart: []string{},
			want: "",
			err:  errors.New("cart empty"),
		},
		{
			name: "Invalid cart",
			cart: []string{"ABCEED"},
			want: "",
			err:  errors.New("invalid cart"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotString, err := ValidateCart(tt.cart)

			if (err != nil) != (tt.err != nil) {
				t.Errorf("Got error = %v, want %v", err, tt.err)
			}

			if gotString != tt.want {
				t.Errorf("Got cart = %v, want %v", err, tt.err)
			}

		})
	}
}
