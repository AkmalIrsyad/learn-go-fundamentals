package main

import "fmt"

// Tipe Data String, len(menghitung jumlah Karakter di String, String[number] = mengambil karakter pada posisi yang ditentukan)

func main() {
	fmt.Println("Akmal")
	fmt.Println("Akmal Irsyad")
	fmt.Println("Akmal Irsyad Dwi Yulianto")

	// Dapet nya byte nya, bukan String
	fmt.Println(len("Eko"))
	fmt.Println("Eko Kurniawan"[0])
	fmt.Println("Eko Kurniawan Khannedy"[1])
}
