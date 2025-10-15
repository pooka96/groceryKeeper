package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/pooka96/groceryKeeper/internal/db"
	"github.com/pooka96/groceryKeeper/internal/inventory"
)

func main() {
	database := db.Connect()
	defer database.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n--- GroceryKeeper ---")
		fmt.Println("1. Add item")
		fmt.Println("2. View inventory")
		fmt.Println("3. Exit")
		fmt.Print("Enter choice: ")

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			fmt.Print("Enter item name: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)

			fmt.Print("Enter quantity: ")
			qtyStr, _ := reader.ReadString('\n')
			qtyStr = strings.TrimSpace(qtyStr)
			qty, _ := strconv.ParseFloat(qtyStr, 64)

			fmt.Print("Enter unit (e.g., kg, g, ml, litre, pcs): ")
			unit, _ := reader.ReadString('\n')
			unit = strings.TrimSpace(unit)

			if err := inventory.AddItem(database, name, qty, unit); err != nil {
				fmt.Println("Error adding item:", err)
			} else {
				fmt.Println("Item added successfully!")
			}

		case "2":
			if err := inventory.PrintInventory(database); err != nil {
				fmt.Println("Error fetching inventory:", err)
			}

		case "3":
			fmt.Println("Exiting... Bye!")
			return

		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}
