package main

import (
	"errors"
	"testing"
)

// newTestInventory gives each test a fresh inventory with one item.
func newTestInventory() *Inventory {
	return &Inventory{Items: []Item{{1, "Pen", 10, 5}}}
}

func TestAdd(t *testing.T) {
	inv := newTestInventory()
	if err := inv.Add(Item{2, "Book", 3, 100}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(inv.Items) != 2 {
		t.Errorf("got %d items, want 2", len(inv.Items))
	}
	if err := inv.Add(Item{1, "Copy", 1, 1}); !errors.Is(err, ErrDuplicateID) {
		t.Errorf("got %v, want duplicate ID error", err)
	}
}

func TestUpdate(t *testing.T) {
	inv := newTestInventory()
	if err := inv.Update(1, 20, 6); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if inv.Items[0].Quantity != 20 || inv.Items[0].Price != 6 {
		t.Errorf("item not updated: %+v", inv.Items[0])
	}
	if err := inv.Update(1, -1, 6); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("got %v, want invalid input error", err)
	}
}

func TestRemove(t *testing.T) {
	inv := newTestInventory()
	if err := inv.Remove(1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(inv.Items) != 0 {
		t.Errorf("got %d items, want 0", len(inv.Items))
	}
	if err := inv.Remove(1); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v, want not found error", err)
	}
}

func TestGetSummary(t *testing.T) {
	got := newTestInventory().GetSummary()
	want := Summary{ItemCount: 1, TotalUnits: 10, TotalValue: 50}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
