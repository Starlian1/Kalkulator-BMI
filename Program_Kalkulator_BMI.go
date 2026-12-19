package main

import "fmt"

func main() {
	var berat, tinggiCm, tinggiM, bmi float64
	var bAwal, bAkhir, tAwal, tAkhir, menu int
	var kategori, ulang string

	ulang = "Y"

	// While-Loop utama agar program dapat diulang (di Go menggunakan keyword 'for')
	for ulang == "Y" || ulang == "y" {

		// For-Loop untuk mencetak garis pembatas header (iterasi tetap = 35)
		for i := 1; i <= 35; i++ {
			fmt.Print("=")
		}
		fmt.Println()
		fmt.Println("=== KALKULATOR BMI & KATEGORI ===")
		fmt.Println("1. Hitung BMI Individu")
		fmt.Println("2. Tampilkan Tabel Simulasi BMI")
		fmt.Print("Pilih menu (1/2): ")
		fmt.Scan(&menu)

		// Struktur Kontrol Percabangan (IF - ELSE IF - ELSE)
		if menu == 1 {
			fmt.Print("Masukkan berat badan (kg) : ")
			fmt.Scan(&berat)
			fmt.Print("Masukkan tinggi badan (cm): ")
			fmt.Scan(&tinggiCm)

			// Validasi input berat dan tinggi tidak boleh <= 0
			if berat <= 0 || tinggiCm <= 0 {
				fmt.Println("Error: Berat dan tinggi badan harus lebih dari 0!")
			} else {
				// Konversi cm ke meter dan hitung BMI
				tinggiM = tinggiCm / 100.0
				bmi = berat / (tinggiM * tinggiM)

				// Percabangan bertingkat untuk menentukan kategori BMI
				if bmi < 18.5 {
					kategori = "Underweight"
				} else if bmi >= 18.5 && bmi < 25.0 {
					kategori = "Normal"
				} else if bmi >= 25.0 && bmi < 30.0 {
					kategori = "Overweight"
				} else {
					kategori = "Obesitas"
				}

				fmt.Printf("Nilai BMI Anda : %.2f\n", bmi)
				fmt.Println("Kategori BMI   :", kategori)
			}

		} else if menu == 2 {
			fmt.Print("Masukkan berat awal dan akhir (kg)  : ")
			fmt.Scan(&bAwal, &bAkhir)
			fmt.Print("Masukkan tinggi awal dan akhir (cm) : ")
			fmt.Scan(&tAwal, &tAkhir)

			// Validasi rentang input tabel simulasi
			if bAwal <= 0 || tAwal <= 0 || bAwal > bAkhir || tAwal > tAkhir {
				fmt.Println("Error: Rentang berat atau tinggi tidak valid!")
			} else {
				fmt.Println("\nTabel Simulasi BMI (kenaikan tiap 5 satuan):")
				// Nested Loop: Outer loop untuk berat (b), Inner loop untuk tinggi (t)
				for b := bAwal; b <= bAkhir; b += 5 {
					for t := tAwal; t <= tAkhir; t += 5 {
						tinggiM = float64(t) / 100.0
						bmi = float64(b) / (tinggiM * tinggiM)
						fmt.Printf("[%dkg/%dcm: %.1f] ", b, t, bmi)
					}
					fmt.Println()
				}
			}

		} else {
			// Penanganan error jika menu tidak valid
			fmt.Println("Error: Pilihan menu tidak valid!")
		}

		fmt.Print("\nApakah ingin menghitung lagi? (Y/T): ")
		fmt.Scan(&ulang)
	}

	fmt.Println("Program selesai. Tetap jaga kesehatan!")
}
