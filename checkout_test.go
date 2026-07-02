package main

import (
	"reflect"
	"testing"
)

func TestCart_ScanItem(t *testing.T) {
	tests := []struct {
		name  string
		items map[string]int
		sku   string
		want  map[string]int
	}{{
		name:  "Scan A",
		items: map[string]int{},
		sku:   "A",
		want:  map[string]int{"A": 1},
	}, {
		name:  "Scan B after A",
		items: map[string]int{"A": 1},
		sku:   "B",
		want:  map[string]int{"A": 1, "B": 1},
	},
		{
			name:  "Scan A after A",
			items: map[string]int{"A": 1},
			sku:   "A",
			want:  map[string]int{"A": 2},
		},
		{
			name:  "Scan A after 2A and B",
			items: map[string]int{"A": 2, "B": 1},
			sku:   "A",
			want:  map[string]int{"A": 3, "B": 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Cart{
				Items: tt.items,
			}
			c.ScanItem(tt.sku)

			if !reflect.DeepEqual(c.Items, tt.want) {
				t.Errorf("ScanItem() got = %v, want %v", c.Items, tt.want)
			}
		})
	}
}

func TestCart_ScanItems(t *testing.T) {

	tests := []struct {
		name       string
		items      map[string]int
		cartString string
		want       map[string]int
	}{
		{
			name:       "A1",
			items:      map[string]int{},
			cartString: "A",
			want:       map[string]int{"A": 1},
		},
		{
			name:       "A2B1",
			items:      map[string]int{},
			cartString: "ABA",
			want:       map[string]int{"A": 2, "B": 1},
		},
		{
			name:       "A2C3D1",
			items:      map[string]int{},
			cartString: "AACDCC",
			want:       map[string]int{"A": 2, "C": 3, "D": 1},
		},
		{
			name:       "A2C3D1 Out of order",
			items:      map[string]int{},
			cartString: "ADCACC",
			want:       map[string]int{"A": 2, "C": 3, "D": 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Cart{
				Items: tt.items,
			}
			c.ScanItems(tt.cartString)

			if !reflect.DeepEqual(c.Items, tt.want) {
				t.Errorf("ScanItems() got = %v, want %v", c.Items, tt.want)
			}
		})
	}
}
