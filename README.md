# Technical Test

## Problem Description

Implement a simple supermarket checkout system that can calculate the total price of scanned items.

- Each product is identified by a SKU, which is represented by a string e.g. `A`, `B`, `C`, `D`.
- Each SKU has a unit price.
- SKUs can also have a single temporary special pricing rule.

### Current Pricing

| SKU | Unit Price | Special Price |
| --- | ---------- | ------------- |
| A   | 50         | 3 for 130     |
| B   | 30         | 2 for 45      |
| C   | 20         | —             |
| D   | 15         | —             |

The checkout should accept items in any order.

**Example:**
Scanning `B`, `A`, `B` should produce a total of:

```
A = 50
B + B (special) = 45
Total = 95
```

## Required Interface

Your solution should implement the following interface:

```go
type Checkout interface {
    ScanItem(sku string)
    GetTotalPrice() int
}
```

## Usage instructions

Run the program as follows:

`go run . <Cart>`

Where `<Cart>` is a string of items in a cart:

For Example
`go run . ACCBDD`