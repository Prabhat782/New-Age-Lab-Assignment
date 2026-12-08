package main

import "fmt"

// report prints whether an operation worked.
func report(action string, err error) {
	if err != nil {
		fmt.Println(action, "-> Error:", err)
		return
	}
	fmt.Println(action, "-> Success")
}

// show prints all items and the summary.
func show(inv *Inventory) {
	fmt.Println("\nID  Name       Qty  Price")
	for _, it := range inv.Items {
		fmt.Printf("%-3d %-10s %-4d %.2f\n", it.ID, it.Name, it.Quantity, it.Price)
	}
	s := inv.GetSummary()
	fmt.Printf("Items: %d, Units: %d, Total value: %.2f\n\n", s.ItemCount, s.TotalUnits, s.TotalValue)
}

func main() {
	inv := &Inventory{}

	report("Add Laptop", inv.Add(Item{1, "Laptop", 5, 50000}))
	report("Add Mouse", inv.Add(Item{2, "Mouse", 20, 500}))
	report("Add Keyboard", inv.Add(Item{3, "Keyboard", 10, 1200}))
	show(inv)

	report("Update Mouse", inv.Update(2, 25, 450))
	report("Remove Keyboard", inv.Remove(3))
	show(inv)

	// These show the error handling.
	report("Add duplicate ID", inv.Add(Item{1, "Phone", 2, 20000}))
	report("Add empty name", inv.Add(Item{4, "", 2, 100}))
	report("Update negative qty", inv.Update(1, -5, 100))
	report("Remove missing item", inv.Remove(99))
}
