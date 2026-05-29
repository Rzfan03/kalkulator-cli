package main

import (
	"fmt"
	"kalkulator-cli/operasi"
	"strconv"
	"os"
)

func main() {
	// cek args
	if len(os.Args) < 4 {
		fmt.Println("Error: Argumen tidak lengkap!")
		fmt.Println("List : + | - | *")
		return
	}

	
	args1 := os.Args[1]
	args2 := os.Args[2]
	args3 := os.Args[3]


	// konversi ke integer
	a, errA := strconv.Atoi(args1)
	b, errB := strconv.Atoi(args3)

	// cek tipe args
	if errA != nil {
		fmt.Println("Error : Argumen pertama bukan angka!\n")
		return
	}
	if errB != nil {
		fmt.Println("Error : Argumen kedua bukan angka!\n")
		return
	}

	
	switch args2 {
		case "+":
		result := operasi.Tambah(a, b)
		fmt.Println(result)
		case "-":
		result := operasi.Kurang(a, b)
		fmt.Println(result)
		case "*":
		result := operasi.Kali(a, b)
		fmt.Println(result)
		default:
		fmt.Println("List")
	}
}
