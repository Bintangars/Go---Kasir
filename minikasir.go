package main

import "fmt"

func main(){
	type list string
	type number int

	var (
		Menu    = [5]list{"Milk", "Coffee", "Sugar", "Tea", "Rice"}
		price   = [5]number{7000, 9000, 10000, 5000, 15000}
		stok    = [5]number{10, 8, 5, 7, 15}
		addStok = [5]number{}

		pil           number
		jumlahBarang  number
		check         list
		total         number
		pilmen        string
	)

	fmt.Println("Product Menu")
	fmt.Println("==========================")

	for {
		for i := 0; i < 5; i++ {
			fmt.Println(i+1, Menu[i], "Price", price[i], "Stock", stok[i])
		}

		fmt.Println("Choose product")
		fmt.Scanln(&pil)

		if pil >= 1 && pil <= 5 {
			fmt.Println("You chose", Menu[pil-1])
			fmt.Println("Quantity")
			fmt.Scanln(&jumlahBarang)

			if jumlahBarang <= 0 {
				fmt.Println("Invalid quantity")
				continue
			}
			if jumlahBarang > stok[pil-1] {
				fmt.Println("Not enough stock")
				continue
			}

			addStok[pil-1] += jumlahBarang
			stok[pil-1] -= jumlahBarang
			fmt.Println("Successfully added to cart")
		}

		fmt.Println("Checkout? [y/n]")
		fmt.Scanln(&check)

		if check == "Y" || check == "y" {
			fmt.Println("\n===== CHECKOUT =====")
			for i := 0; i < 5; i++ {
				if addStok[i] > 0 {
					fmt.Println(
						Menu[i],
						addStok[i], "x",
						price[i], "=",
						addStok[i]*price[i],
					)
					total += addStok[i] * price[i]
				}
			}

		} else if check == "N" || check == "n" {
			return
		}

		fmt.Println("--------------------")
		fmt.Println("TOTAL =", total)

		fmt.Println("Add more items? y/n")
		fmt.Scanln(&pilmen)

		if pilmen == "Y" || pilmen == "y" {
			total = 0
		} else if pilmen == "N" || pilmen == "n" {
			fmt.Println("Thank you")
			break
		}
	}
}