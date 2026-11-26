# Golang Dasar

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Status](https://img.shields.io/badge/Status-Learning-brightgreen?style=for-the-badge)

Catatan dan latihan kode saat belajar pemrograman Golang dari dasar bersama Programmer Zaman Now (Eko Kurniawan Khannedy) sebagai bekal membangun layanan backend.

## Referensi Belajar
* Playlist YouTube: [Pemrograman Go-Lang Pemula - Programmer Zaman Now](https://youtube.com/playlist?list=PL-CtdCApEFH-0i9dzMzLw6FKVrFWv3QvQ&si=HeRefYJeSq4UMQXQ)

## Preview Kode
![Preview Kode Golang](assets/preview.jpg)

---

## Progres Belajar

### Bagian 1: Pengenalan & Tipe Data Dasar
- [x] Hello World (`helloworld.go`)
- [x] Multiple Main Function / Sample (`sample.go`)
- [x] Tipe Data Number (`number.go`)
- [x] Tipe Data Boolean (`boolean.go`)
- [x] Tipe Data String (`string.go`)
- [x] Variable (`variable.go`)
- [x] Constant (`constant.go`)
- [ ] Konversi Tipe Data
- [ ] Type Declarations
- [ ] Operasi Matematika
- [ ] Operasi Perbandingan
- [ ] Operasi Boolean

### Bagian 2: Struktur Data & Alur Kontrol
- [ ] Tipe Data Array
- [ ] Tipe Data Slice
- [ ] Tipe Data Map
- [ ] If Expression
- [ ] Switch Expression
- [ ] For Loops
- [ ] Break & Continue

### Bagian 3: Function, Struct, Pointer & Error
- [ ] Function (Parameter, Return Value, Multiple Return, Named Return)
- [ ] Variadic Function, Function Value, Anonymous & Recursive Function
- [ ] Closure, Defer, Panic & Recover
- [ ] Struct & Struct Method
- [ ] Interface & Empty Interface (`any`)
- [ ] Nil & Type Assertions
- [ ] Pointer (Function & Method)
- [ ] Package & Import
- [ ] Access Modifier
- [ ] Package Initialization
- [ ] Error & Custom Error

---

## Ringkasan Poin Penting (Catatan Cepat)

* **Struktur Program (`helloworld.go`)**: Setiap program Go yang bisa dieksekusi wajib berada di dalam `package main` dan memiliki fungsi utama `func main()`.
* **Tipe Data Dasar (`number.go`, `boolean.go`, `string.go`)**:
  * **Number**: Terbagi menjadi bilangan bulat (`int8`–`int64`, `uint8`–`uint64`, `int`) dan desimal (`float32`, `float64`)[cite: 1].
  * **Boolean**: Hanya memiliki dua nilai, yaitu `true` dan `false`[cite: 1].
  * **String**: Kumpulan karakter yang diapit tanda petik ganda (`"..."`), dengan panjang karakter bisa dicek memakai `len("teks")`[cite: 1].
* **Variable (`variable.go`)**: Variabel di Go bersifat *statically typed* (tipe datanya tetap). Bisa dideklarasikan secara eksplisit (`var nama string = "..."`), otomatis (`var nama = "..."`), atau *short declaration* di dalam fungsi (`nama := "..."`)[cite: 1].
* **Constant (`constant.go`)**: Nilai tetap yang tidak bisa diubah setelah dideklarasikan menggunakan kata kunci `const`[cite: 1]. Berbeda dengan variabel biasa, `const` tidak akan memunculkan *error* kompilasi meskipun belum dipakai di dalam kode[cite: 1].

---

## Cara Menjalankan Kode

Buka terminal di direktori proyek (`BELAJAR-GO`), lalu jalankan salah satu file secara langsung:

```bash
go run constant.go