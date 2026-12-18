package main

import "fmt"

func main() {
	// Deklarasi seluruh tipe data dasar: int, float64, string, bool
	var jumlahBatch, pilihanProduk, targetProduksi, kapasitasMesin, totalProdukSukses int
	var stokBahanAwal, takaranPerUnit, hargaBahanPerKg, hargaJualPerUnit float64
	var kebutuhanBahan, biayaBahan, biayaOperasional, totalModal, omzet, keuntungan, totalKeuntunganHarian float64
	var namaProduk, statusPromoInput, lanjut string
	var isPromoGrosir, inputValid bool

	lanjut = "y"
	jumlahBatch = 0
	totalProdukSukses = 0
	totalKeuntunganHarian = 0
	kapasitasMesin = 500

	fmt.Println("==========================================================")
	fmt.Println("   SISTEM PENGELOLAAN PRODUKSI & PERSEDIAAN BAHAN UMKM    ")
	fmt.Println("==========================================================")

	// Input stok awal bahan baku di gudang dengan validasi
	inputValid = false
	for !inputValid {
		fmt.Print("Masukkan stok awal bahan baku utama di gudang (kg): ")
		fmt.Scanln(&stokBahanAwal)
		if stokBahanAwal > 0 {
			inputValid = true
		} else {
			fmt.Println("[Error] Stok bahan baku harus lebih dari 0 kg! Silakan ulangi.")
		}
	}

	// Perulangan utama untuk memproses beberapa batch produksi
	for lanjut == "y" || lanjut == "Y" {
		jumlahBatch++
		fmt.Printf("\n--- BATCH PRODUKSI KE-%d (Stok Tersedia: %.2f kg) ---\n", jumlahBatch, stokBahanAwal)

		// 1. Validasi Pilihan Jenis Produk UMKM
		inputValid = false
		for !inputValid {
			fmt.Println("Pilih Jenis Produk yang Diproduksi:")
			fmt.Println("  1. Roti Manis (Takaran: 0.25 kg/unit | Jual: Rp 8.000/unit)")
			fmt.Println("  2. Kue Kering (Takaran: 0.50 kg/unit | Jual: Rp 25.000/unit)")
			fmt.Print("Masukkan pilihan produk (1/2): ")
			fmt.Scanln(&pilihanProduk)

			if pilihanProduk == 1 {
				namaProduk = "Roti Manis"
				takaranPerUnit = 0.25
				hargaBahanPerKg = 16000
				hargaJualPerUnit = 8000
				inputValid = true
			} else if pilihanProduk == 2 {
				namaProduk = "Kue Kering"
				takaranPerUnit = 0.50
				hargaBahanPerKg = 20000
				hargaJualPerUnit = 25000
				inputValid = true
			} else {
				fmt.Println("[Error] Pilihan tidak valid! Masukkan angka 1 atau 2.")
			}
		}

		// 2. Validasi Target Jumlah Produksi & Kapasitas Mesin
		inputValid = false
		for !inputValid {
			fmt.Printf("Masukkan target jumlah produksi (unit, maks %d): ", kapasitasMesin)
			fmt.Scanln(&targetProduksi)

			if targetProduksi > 0 && targetProduksi <= kapasitasMesin {
				inputValid = true
			} else {
				fmt.Printf("[Error] Target produksi harus antara 1 sampai %d unit!\n", kapasitasMesin)
			}
		}

		// 3. Validasi Status Pesanan Grosir (Tipe Data Boolean)
		inputValid = false
		for !inputValid {
			fmt.Print("Apakah pesanan partai besar/grosir? (y/n): ")
			fmt.Scanln(&statusPromoInput)

			if statusPromoInput == "y" || statusPromoInput == "Y" {
				isPromoGrosir = true
				inputValid = true
			} else if statusPromoInput == "n" || statusPromoInput == "N" {
				isPromoGrosir = false
				inputValid = true
			} else {
				fmt.Println("[Error] Input salah! Ketik 'y' untuk Ya atau 'n' untuk Tidak.")
			}
		}

		// 4. Pengecekan Persediaan Bahan Baku & Kalkulasi Produksi
		kebutuhanBahan = float64(targetProduksi) * takaranPerUnit

		if kebutuhanBahan <= stokBahanAwal {
			// Kurangi stok bahan di gudang
			stokBahanAwal -= kebutuhanBahan

			// Hitung modal (bahan baku + biaya operasional Rp 1.000/unit)
			biayaBahan = kebutuhanBahan * hargaBahanPerKg
			biayaOperasional = float64(targetProduksi) * 1000
			totalModal = biayaBahan + biayaOperasional

			// Hitung omzet & diskon grosir 5% jika berlaku
			omzet = float64(targetProduksi) * hargaJualPerUnit
			if isPromoGrosir {
				omzet -= omzet * 0.05
			}

			keuntungan = omzet - totalModal
			totalProdukSukses += targetProduksi
			totalKeuntunganHarian += keuntungan

			// Output Laporan Batch Produksi
			fmt.Println("\n----------------------------------------------------------")
			fmt.Println("              LAPORAN BATCH PRODUKSI BERHASIL             ")
			fmt.Println("----------------------------------------------------------")
			fmt.Printf("Jenis Produk       : %s\n", namaProduk)
			fmt.Printf("Jumlah Diproduksi  : %d unit\n", targetProduksi)
			fmt.Printf("Bahan Baku Dipakai : %.2f kg\n", kebutuhanBahan)
			fmt.Printf("Sisa Stok Bahan    : %.2f kg\n", stokBahanAwal)
			fmt.Printf("Status Grosir      : %t\n", isPromoGrosir)
			fmt.Printf("Total Modal        : Rp %.0f\n", totalModal)
			fmt.Printf("Omzet Penjualan    : Rp %.0f\n", omzet)
			fmt.Printf("Estimasi Laba      : Rp %.0f\n", keuntungan)
			fmt.Println("----------------------------------------------------------")
		} else {
			// Penanganan jika stok bahan tidak mencukupi
			fmt.Println("\n[PERINGATAN] Produksi dibatalkan karena stok bahan baku kurang!")
			fmt.Printf("Kebutuhan bahan: %.2f kg | Stok tersedia: %.2f kg\n", kebutuhanBahan, stokBahanAwal)
		}

		// Konfirmasi lanjut batch produksi berikutnya
		fmt.Print("\nIngin memproses batch produksi berikutnya? (y/n): ")
		fmt.Scanln(&lanjut)
	}

	// 5. Rekap Akhir Harian Produksi & Persediaan
	fmt.Println("\n==========================================================")
	fmt.Println("              REKAP HARIAN PRODUKSI UMKM                  ")
	fmt.Println("==========================================================")
	fmt.Printf("Total Batch Diproses : %d batch\n", jumlahBatch)
	fmt.Printf("Total Produk Jadi    : %d unit\n", totalProdukSukses)
	fmt.Printf("Sisa Bahan di Gudang : %.2f kg\n", stokBahanAwal)
	fmt.Printf("Total Estimasi Laba  : Rp %.0f\n", totalKeuntunganHarian)
	fmt.Println("==========================================================")
	fmt.Println("Terima kasih telah menggunakan sistem manajemen UMKM!")
}
