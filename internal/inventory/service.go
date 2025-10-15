package inventory

import (
	"database/sql"
	"fmt"
)

func AddItem(db *sql.DB, name string, quantity float64, unit string) error {
	_, err := db.Exec(`INSERT INTO groceries (name, quantity, unit) VALUES (?, ?, ?)`, name, quantity, unit)
	return err
}

func ListItems(db *sql.DB) ([]Inventory, error) {
	rows, err := db.Query("SELECT name, quantity, unit FROM groceries")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Inventory
	for rows.Next() {
		var g Inventory
		if err := rows.Scan(&g.Name, &g.Quantity, &g.Unit); err != nil {
			return nil, err
		}
		items = append(items, g)
	}
	return items, nil
}

func PrintInventory(db *sql.DB) error {
	items, err := ListItems(db)
	if err != nil {
		return err
	}

	fmt.Println("\nCurrent Inventory:")
	for _, item := range items {
		fmt.Printf("- %s: %.2f %s\n", item.Name, item.Quantity, item.Unit)
	}
	return nil
}
