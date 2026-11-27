package main

import (
	"fmt"
	"strconv"
)

func main() {
	teks := "Go"

	// 1. Byte ([]byte) vs String (string)

	// Mengubah String menjadi Slice of byte ([]byte)
	bytes := []byte(teks)
	fmt.Println("Sebagai byte: ", bytes) // [71 111] -> 'G'=71, 'o'=111

	// Mengubah satu byte menjadi karakter string
	hurufPertama := string(bytes[0])
	fmt.Println("Huruf Pertama: ", hurufPertama) // "G"

	// Mengubah Kembali seluruh slice byte menjadi string
	kembaliKeString := string(bytes)
	fmt.Println("Kembali Ke String: ", kembaliKeString)

	// 2. Hati-hati string(angka) vs strconv.Itoa(angka)
	angka := 65

	// Salah Kaprah Umum: Mengira ini menghasikan "65"
	dariByteAtauKode := string(angka)
	fmt.Println("string(65):", dariByteAtauKode) // "A"

	// Cara yang Benar untuk mengubah int ke String angka ("65")
	teksAngka := strconv.Itoa(angka)
	fmt.Println("strconv.Itoa(65):", teksAngka) // "65"

	// 3. Mengubah byte langsung di dalam slice []byte
	kata := "hallo"
	b := []byte(kata)

	// mengubah 'h' (104) menjadi 'H' (72)
	b[0] = 'H'

	hasil := string(b)
	fmt.Println(hasil)
}
