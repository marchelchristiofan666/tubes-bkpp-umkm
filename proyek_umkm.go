package main

import "fmt"

func main() {
	var jumlahBatch, produk, jumlah int
	var stok, butuhBahan, biaya, laba, totalLaba float64
	var member string
	var diskonAktif bool

	totalLaba = 0

	fmt.Print("Masukkan stok awal bahan (kg): ")
	fmt.Scanln(&stok)

	fmt.Print("Berapa kali batch produksi yang akan diproses? ")
	fmt.Scanln(&jumlahBatch)

	// Struktur for loop standar (menghitung dari batch ke-1 sampai jumlahBatch)
	for i := 1; i <= jumlahBatch; i++ {
		fmt.Printf("\n--- Batch Produksi ke-%d ---\n", i)

		fmt.Print("Produk (1. Roti | 2. Kue): ")
		fmt.Scanln(&produk)

		fmt.Print("Jumlah produksi (unit): ")
		fmt.Scanln(&jumlah)

		fmt.Print("Pelanggan tetap/diskon? (y/n): ")
		fmt.Scanln(&member)

		diskonAktif = (member == "y")

		if produk == 1 {
			butuhBahan = float64(jumlah) * 0.25
			biaya = float64(jumlah) * 5000
			laba = float64(jumlah) * 3000
		} else {
			butuhBahan = float64(jumlah) * 0.50
			biaya = float64(jumlah) * 10000
			laba = float64(jumlah) * 10000
		}

		if diskonAktif {
			laba = laba * 0.9
		}

		if jumlah > 0 && butuhBahan <= stok {
			stok = stok - butuhBahan
			totalLaba = totalLaba + laba
			fmt.Printf("Sukses! Biaya: Rp %.0f | Laba: Rp %.0f | Sisa stok: %.2f kg\n", biaya, laba, stok)
		} else {
			fmt.Println("Gagal: Jumlah tidak valid atau stok habis!")
		}
	}

	fmt.Printf("\nSelesai. Sisa Stok: %.2f kg | Total Laba: Rp %.0f\n", stok, totalLaba)
}
