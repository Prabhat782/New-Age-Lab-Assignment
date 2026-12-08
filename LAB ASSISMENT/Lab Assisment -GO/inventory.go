package main

import (
	"errors"
	"fmt"
	"strings"
)

// Item is one product in the inventory.
type Item struct {
	ID       int
	Name     string
	Quantity int
	Price    float64
}

// Inventory stores all items in a slice.
type Inventory struct {
	Items []Item
}

// Summary holds the calculated statistics.
type Summary struct {
	ItemCount  int     // number of different items
	TotalUnits int     // sum of all quantities
	TotalValue float64 // sum of quantity * price
}

// Named errors, so callers and tests can check which one happened.
var (
	ErrInvalidInput = errors.New("invalid input")
	ErrDuplicateID  = errors.New("duplicate ID")
	ErrNotFound     = errors.New("item not found")
)

// findIndex returns the position of an item in the slice, or -1.
func (inv *Inventory) findIndex(id int) int {
	for i, item := range inv.Items {
		if item.ID == id {
			return i
		}
	}
	return -1
}

// validate checks quantity and price.
func validate(quantity int, price float64) error {
	if quantity < 0 {
		return fmt.Errorf("%w: quantity cannot be negative", ErrInvalidInput)
	}
	if price < 0 {
		return fmt.Errorf("%w: price cannot be negative", ErrInvalidInput)
	}
	return nil
}

// Add puts a new item into the inventory.
func (inv *Inventory) Add(item Item) error {
	if item.ID <= 0 {
		return fmt.Errorf("%w: ID must be positive", ErrInvalidInput)
	}
	if strings.TrimSpace(item.Name) == "" {
		return fmt.Errorf("%w: name cannot be empty", ErrInvalidInput)
	}
	if err := validate(item.Quantity, item.Price); err != nil {
		return err
	}
	if inv.findIndex(item.ID) != -1 {
		return fmt.Errorf("%w: %d", ErrDuplicateID, item.ID)
	}
	inv.Items = append(inv.Items, item)
	return nil
}

// Update changes the quantity and price of an existing item.
func (inv *Inventory) Update(id, quantity int, price float64) error {
	if err := validate(quantity, price); err != nil {
		return err
	}
	i := inv.findIndex(id)
	if i == -1 {
		return fmt.Errorf("%w: ID %d", ErrNotFound, id)
	}
	inv.Items[i].Quantity = quantity
	inv.Items[i].Price = price
	return nil
}

// Remove deletes an item by ID.
func (inv *Inventory) Remove(id int) error {
	i := inv.findIndex(id)
	if i == -1 {
		return fmt.Errorf("%w: ID %d", ErrNotFound, id)
	}
	// Join the part before the item with the part after it.
	inv.Items = append(inv.Items[:i], inv.Items[i+1:]...)
	return nil
}

// computeSummary calculates statistics and sends the result on a channel.
func computeSummary(items []Item, result chan<- Summary) {
	s := Summary{ItemCount: len(items)}
	for _, item := range items {
		s.TotalUnits += item.Quantity
		s.TotalValue += float64(item.Quantity) * item.Price
	}
	result <- s
}

// GetSummary runs computeSummary in a goroutine and waits for the answer.
func (inv *Inventory) GetSummary() Summary {
	result := make(chan Summary)
	go computeSummary(inv.Items, result)
	return <-result
}
