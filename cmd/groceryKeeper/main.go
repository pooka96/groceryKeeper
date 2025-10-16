package main

import (
	"bufio"
	"fmt"
	"groceryKeeper/internal/ai"
	"os"
	"strconv"
	"strings"
	"time"

	"groceryKeeper/internal/db"
	"groceryKeeper/internal/inventory"
)

func main() {
	database := db.Connect()
	defer database.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n--- GroceryKeeper ---")
		fmt.Println("1. Add item")
		fmt.Println("2. View inventory")
		fmt.Println("3. Enter prompt for cooking")
		fmt.Println("4. Exit")
		fmt.Print("Enter choice: ")

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			fmt.Print("Enter item name, quantity, unit, category, expiry date: ")
			item, _ := reader.ReadString('\n')
			item = strings.TrimSpace(item)
			itemDetails := strings.Split(item, ",")
			quantity, _ := strconv.ParseFloat(itemDetails[1], 64)
			expiryDate, _ := time.Parse(time.DateTime, itemDetails[4])

			if err := inventory.AddItem(database, inventory.Inventory{
				Name:       itemDetails[0],
				Quantity:   quantity,
				Unit:       itemDetails[2],
				Category:   itemDetails[3],
				ExpiryDate: expiryDate,
			}); err != nil {
				fmt.Println("Error adding item:", err)
			} else {
				fmt.Println("Item added successfully!")
			}

		case "2":
			if err := inventory.PrintInventory(database); err != nil {
				fmt.Println("Error fetching inventory:", err)
			}

		case "3":
			fmt.Print("Enter prompt for cooking:")
			prompt, _ := reader.ReadString('\n')
			prompt = strings.TrimSpace(prompt)

			chatGptPrompt, _ := inventory.PromptGenerator(database, prompt)
			chatGptResponse, _ := ai.GetCookingSuggestions(chatGptPrompt)

			fmt.Print(chatGptResponse)

		case "4":
			fmt.Println("Exiting... Bye!")
			return

		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}
