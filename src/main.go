package main

import "fmt"

func main() {
	// ========================================================
	// 1. INISIALISASI DATA PRODUK, STOK, DAN PENJUALAN
	// ========================================================
	nama1 := "Air Mineral"
	harga1 := 5000
	stok1 := 10
	terjual1 := 0

	nama2 := "Teh Botol"
	harga2 := 7000
	stok2 := 8
	terjual2 := 0

	nama3 := "Kopi Kaleng"
	harga3 := 8000
	stok3 := 6
	terjual3 := 0

	nama4 := "Roti Cokelat"
	harga4 := 10000
	stok4 := 5
	terjual4 := 0

	totalPendapatan := 0
	ulang := "y"

	// ========================================================
	// 2. PERULANGAN UTAMA PROGRAM (WHILE LOOP)
	// ========================================================
	for ulang == "y" || ulang == "Y" {
		fmt.Println("=============================================")
		fmt.Println("          SIMULASI VENDING MACHINE")
		fmt.Println("=============================================")
		fmt.Printf("1. %-12s - Rp %-6d (Sisa Stok: %d)\n", nama1, harga1, stok1)
		fmt.Printf("2. %-12s - Rp %-6d (Sisa Stok: %d)\n", nama2, harga2, stok2)
		fmt.Printf("3. %-12s - Rp %-6d (Sisa Stok: %d)\n", nama3, harga3, stok3)
		fmt.Printf("4. %-12s - Rp %-6d (Sisa Stok: %d)\n", nama4, harga4, stok4)
		fmt.Println("---------------------------------------------")

		// Input pilihan produk
		var pilihan int
		fmt.Print("Pilih nomor produk (1-4): ")
		fmt.Scan(&pilihan)

		// Pengecekan 1: Validasi nomor produk
		if pilihan < 1 || pilihan > 4 {
			fmt.Println("\n[ERROR] Pilihan produk tidak valid!")
		} else {
			// Menentukan data produk yang dipilih
			namaPilihan := ""
			hargaPilihan := 0
			stokPilihan := 0

			switch pilihan {
			case 1:
				namaPilihan = nama1
				hargaPilihan = harga1
				stokPilihan = stok1
			case 2:
				namaPilihan = nama2
				hargaPilihan = harga2
				stokPilihan = stok2
			case 3:
				namaPilihan = nama3
				hargaPilihan = harga3
				stokPilihan = stok3
			case 4:
				namaPilihan = nama4
				hargaPilihan = harga4
				stokPilihan = stok4
			}

			// Pengecekan 2: Ketersediaan stok produk
			if stokPilihan <= 0 {
				fmt.Printf("\n[ERROR] Maaf, stok %s sudah habis!\n", namaPilihan)
			} else {
				// Input jumlah pembelian
				var jumlah int
				fmt.Printf("Anda memilih: %s (Harga: Rp %d)\n", namaPilihan, hargaPilihan)
				fmt.Print("Masukkan jumlah pembelian: ")
				fmt.Scan(&jumlah)

				// Pengecekan 3: Validasi jumlah pembelian
				if jumlah <= 0 {
					fmt.Println("\n[ERROR] Jumlah pembelian harus lebih dari nol!")
				} else if jumlah > stokPilihan {
					fmt.Printf("\n[ERROR] Jumlah pembelian (%d) melebihi stok yang tersedia (%d)!\n", jumlah, stokPilihan)
				} else {
					// Perhitungan total harga pembelian
					totalHarga := hargaPilihan * jumlah
					fmt.Printf("\nTotal Pembayaran: Rp %d\n", totalHarga)

					// Input uang pembayaran
					var uang int
					fmt.Print("Masukkan uang pembayaran: Rp ")
					fmt.Scan(&uang)

					// Pengecekan 4: Kecukupan uang pembayaran
					if uang < totalHarga {
						kekurangan := totalHarga - uang
						fmt.Printf("\n[GAGAL] Uang Anda kurang Rp %d!\n", kekurangan)
						fmt.Println("Transaksi dibatalkan. Uang Anda dikembalikan sepenuhnya.")
					} else {
						// Perhitungan kembalian
						kembalian := uang - totalHarga

						// Pembaruan stok dan pencatatan data penjualan
						switch pilihan {
						case 1:
							stok1 -= jumlah
							terjual1 += jumlah
						case 2:
							stok2 -= jumlah
							terjual2 += jumlah
						case 3:
							stok3 -= jumlah
							terjual3 += jumlah
						case 4:
							stok4 -= jumlah
							terjual4 += jumlah
						}

						totalPendapatan += totalHarga

						// Tampilan struk transaksi berhasil
						fmt.Println("\n---------------------------------------------")
						fmt.Println("             TRANSAKSI BERHASIL")
						fmt.Println("---------------------------------------------")
						fmt.Printf("Produk dibeli  : %s\n", namaPilihan)
						fmt.Printf("Jumlah         : %d unit\n", jumlah)
						fmt.Printf("Total Biaya    : Rp %d\n", totalHarga)
						fmt.Printf("Uang Diterima  : Rp %d\n", uang)
						fmt.Printf("Uang Kembalian : Rp %d\n", kembalian)
						fmt.Println("Silakan ambil produk dan uang kembalian Anda.")
						fmt.Println("---------------------------------------------")
					}
				}
			}
		}

		// Konfirmasi perulangan transaksi
		fmt.Print("\nApakah ingin membeli lagi? (y/n): ")
		fmt.Scan(&ulang)
		fmt.Println()
	}

	// ========================================================
	// 3. LAPORAN PENJUALAN AKHIR (KETIKA SELESAI)
	// ========================================================
	totalUnitTerjual := terjual1 + terjual2 + terjual3 + terjual4

	fmt.Println("=============================================")
	fmt.Println("           LAPORAN PENJUALAN AKHIR")
	fmt.Println("=============================================")
	fmt.Printf("1. %-12s | Terjual: %2d unit | Sisa Stok: %2d\n", nama1, terjual1, stok1)
	fmt.Printf("2. %-12s | Terjual: %2d unit | Sisa Stok: %2d\n", nama2, terjual2, stok2)
	fmt.Printf("3. %-12s | Terjual: %2d unit | Sisa Stok: %2d\n", nama3, terjual3, stok3)
	fmt.Printf("4. %-12s | Terjual: %2d unit | Sisa Stok: %2d\n", nama4, terjual4, stok4)
	fmt.Println("---------------------------------------------")
	fmt.Printf("Total Produk Terjual : %d unit\n", totalUnitTerjual)
	fmt.Printf("Total Pendapatan     : Rp %d\n", totalPendapatan)
	fmt.Println("=============================================")
	fmt.Println("Terima kasih telah menggunakan sistem Vending Machine!")
}
