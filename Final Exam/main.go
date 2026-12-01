package main

import "fmt"

type Book struct {
	Title  string
	Price  float64
	Copies int
}

func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}

func (b *Book) ApplyDiscount(percent float64) {
	b.Price = b.Price - (b.Price * percent / 100)
}

func main() {
	b1 := Book{"The Go Programming Language", 450, 10}
	b2 := Book{"Concurrency in Go", 600, 5}

	fmt.Printf("%s - total value: %.2f\n", b1.Title, b1.TotalValue())
	fmt.Printf("%s - total value: %.2f\n", b2.Title, b2.TotalValue())

	b1.ApplyDiscount(10)

	fmt.Println("After 10% discount on first book:")
	fmt.Printf("%s - new price: %.2f, total value: %.2f\n", b1.Title, b1.Price, b1.TotalValue())
}