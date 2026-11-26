package main

import "fmt"

// Variable

func main() {

	name := "Akmal Irsyad Dwi Yulianto"
	fmt.Println(name)

	name = "Eko Khannedy"
	fmt.Println(name)

	// Deklarasi multiple Variable Golang harus Bikin Sesuatu harus di gunakan
	var (
		firstName  = "Akmal"
		middleName = "Irsyad"
		lastName   = "Dwi"
	)

	fmt.Println(firstName)
	fmt.Println(middleName)
	fmt.Println(lastName)
}
