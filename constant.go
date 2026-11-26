package main

import "fmt"

func main() {
	const firstName string = "Akmal"
	const lastName = "khannedy"

	fmt.Println(firstName)
	fmt.Println(lastName)

	// Error
	// firstName = "Budi"
	// lastName = "Joko"

	// Deklarasi Multiple constant

	const (
		merk  string = "Honda Civic"
		years        = 2022
	)

	fmt.Println(merk)
	fmt.Println(years)
}
