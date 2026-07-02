package main

import "strings"

type Checkout interface {
	ScanItem(sku string)
	GetTotalPrice() int
}

type SpecialOffer struct {
	Quantity int
	Price    int
}

type Product struct {
	SKU          string
	UnitPrice    int
	SpecialOffer *SpecialOffer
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
	total := 0
	for sku, quantity := range c.Items {
		product := productMap[sku]
		total += calculatePriceByItem(product, quantity)
	}
	return total
}

func calculatePriceByItem(product Product, quantity int) int {
	if product.SpecialOffer != nil && product.SpecialOffer.Quantity <= quantity {
		//Can do in one line
		//return (quantity/product.SpecialOffer.Quantity)*product.SpecialOffer.Price + (quantity%product.SpecialOffer.Quantity)*product.UnitPrice

		//But this approach seems more readable to me
		offerPrice := product.SpecialOffer.Price
		offerQuantity := product.SpecialOffer.Quantity

		return (quantity/offerQuantity)*offerPrice + (quantity%offerQuantity)*product.UnitPrice
	}
	return product.UnitPrice * quantity
}

var products = []Product{{
	SKU:       "A",
	UnitPrice: 50,
	SpecialOffer: &SpecialOffer{
		Quantity: 3,
		Price:    130,
	},
}, {
	SKU:       "B",
	UnitPrice: 30,
	SpecialOffer: &SpecialOffer{
		Quantity: 2,
		Price:    45,
	},
}, {
	SKU:       "C",
	UnitPrice: 20,
}, {
	SKU:       "D",
	UnitPrice: 15,
},
}

var productMap = func() map[string]Product {
	m := make(map[string]Product)
	for _, p := range products {
		m[p.SKU] = p
	}
	return m
}()
