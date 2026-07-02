package main

import "strings"

type Checkout interface {
	ScanItem(sku string)
	GetTotalPrice() int
}

type Product struct {
	SKU          string
	UnitPrice    int
	SpecialPrice map[int]int
}

type Cart struct {
	Items map[string]int
}

func (c *Cart) ScanItem(sku string) {
	c.Items[sku] += 1
}

func (c *Cart) ScanItems(cartString string) {
	for _, sku := range strings.Split(cartString, "") {
		c.ScanItem(sku)
	}
}

func (c *Cart) GetTotalPrice() int {
	return 0
}

var products = []Product{{
	SKU:          "A",
	UnitPrice:    50,
	SpecialPrice: map[int]int{3: 130},
}, {
	SKU:          "B",
	UnitPrice:    30,
	SpecialPrice: map[int]int{2: 45},
}, {
	SKU:          "C",
	UnitPrice:    20,
	SpecialPrice: nil,
}, {
	SKU:          "D",
	UnitPrice:    15,
	SpecialPrice: nil,
},
}
