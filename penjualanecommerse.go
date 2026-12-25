package main

import "fmt"

func main() {
	namaProduk := [3]string{"Kaos", "Hoodie", "Jaket"}
	hargaProduk := [3]int{100000, 200000, 300000}
	diskonProduk := [3]int{0, 10, 15} // Diskon per produk dalam persen (%)

	namaKurir := [3]string{"Reguler-Dalam-Kota", "Reguler-Luar-Kota", "Express"}
	biayaOngkir := [3]int{10000, 20000, 30000}

	kodeVoucher := [3]string{"HEMAT20", "CASHBACK30", "ONGKIRFREE"}
	jenisVoucher := [3]string{"diskon", "cashback", "ongkir"}
	nilaiVoucher := [3]int{20, 30, 100}          // Persentase promo (%)
	maxCapVoucher := [3]int{50000, 40000, 20000} // Batas maksimum potongan (Rp)

	var riwayatTransaksi [50]int
	jumlahTransaksi := 0

	var menu int
	for {
		fmt.Println("\n===== RIWEN STORE =====")
		fmt.Println("1. Transaksi Baru")
		fmt.Println("2. Lihat Riwayat Transaksi")
		fmt.Println("3. Keluar")
		fmt.Print("Pilih menu (1-3): ")
		fmt.Scan(&menu)

		if menu == 3 {
			fmt.Println("Program selesai. Terima kasih!")
			break
		} else if menu == 2 {
			fmt.Println("\n--- RIWAYAT TRANSAKSI BERHASIL ---")
			if jumlahTransaksi == 0 {
				fmt.Println("Belum ada transaksi.")
			} else {
				totalOmzet := 0
				for i := 0; i < jumlahTransaksi; i++ {
					fmt.Printf("Transaksi #%d : Rp%d\n", i+1, riwayatTransaksi[i])
					totalOmzet += riwayatTransaksi[i]
				}
				fmt.Printf("Total Pendapatan Toko: Rp%d\n", totalOmzet)
			}
			continue
		} else if menu != 1 {
			fmt.Println("Menu tidak valid!")
			continue
		}

		var keranjang [3]int // Menyimpan jumlah beli per indeks produk (0: Kaos, 1: Hoodie, 2: Jaket)
		tambah := "y"

		for tambah == "y" {
			fmt.Println("\nDaftar Produk:")
			for i := 0; i < 3; i++ {
				fmt.Printf("%d. %-8s - Rp%d (Diskon Produk: %d%%)\n", i+1, namaProduk[i], hargaProduk[i], diskonProduk[i])
			}

			var pilihan, jumlah int
			fmt.Print("Pilih produk (1-3): ")
			fmt.Scan(&pilihan)

			if pilihan < 1 || pilihan > 3 {
				fmt.Println("Produk tidak tersedia!")
				continue
			}

			fmt.Print("Jumlah barang: ")
			fmt.Scan(&jumlah)

			if jumlah <= 0 {
				fmt.Println("Jumlah barang harus lebih dari 0!")
				continue
			}

			keranjang[pilihan-1] += jumlah

			fmt.Print("Ingin menambah/mengubah produk lain? (y/n): ")
			fmt.Scan(&tambah)
		}

		subtotal := 0
		totalDiskonProduk := 0
		for i := 0; i < 3; i++ {
			if keranjang[i] > 0 {
				potonganItem := (hargaProduk[i] * diskonProduk[i] / 100) * keranjang[i]
				hargaNetItem := (hargaProduk[i] * keranjang[i]) - potonganItem
				totalDiskonProduk += potonganItem
				subtotal += hargaNetItem
			}
		}

		var pilihKurir int
		for {
			fmt.Println("\nPilih Pengiriman:")
			for i := 0; i < 3; i++ {
				fmt.Printf("%d. %-20s - Rp%d\n", i+1, namaKurir[i], biayaOngkir[i])
			}
			fmt.Print("Pilih kurir (1-3): ")
			fmt.Scan(&pilihKurir)

			if pilihKurir >= 1 && pilihKurir <= 3 {
				break
			}
			fmt.Println("Pilihan kurir tidak valid!")
		}
		ongkir := biayaOngkir[pilihKurir-1]

		fmt.Println("\nVoucher Tersedia: HEMAT20 (Diskon 20% maks 50rb) | CASHBACK30 (Cashback 30% maks 40rb) | ONGKIRFREE (Potongan ongkir maks 20rb)")
		var inputVoucher string
		fmt.Print("Masukkan kode voucher (ketik '-' jika tidak ada): ")
		fmt.Scan(&inputVoucher)

		potonganVoucher := 0
		potonganOngkir := 0
		cashback := 0
		idxVoucher := -1

		for i := 0; i < 3; i++ {
			if inputVoucher == kodeVoucher[i] {
				idxVoucher = i
				break
			}
		}

		if idxVoucher != -1 {
			if jenisVoucher[idxVoucher] == "diskon" {
				potonganVoucher = subtotal * nilaiVoucher[idxVoucher] / 100
				if potonganVoucher > maxCapVoucher[idxVoucher] {
					potonganVoucher = maxCapVoucher[idxVoucher]
				}
			} else if jenisVoucher[idxVoucher] == "cashback" {
				cashback = subtotal * nilaiVoucher[idxVoucher] / 100
				if cashback > maxCapVoucher[idxVoucher] {
					cashback = maxCapVoucher[idxVoucher]
				}
			} else if jenisVoucher[idxVoucher] == "ongkir" {
				potonganOngkir = ongkir * nilaiVoucher[idxVoucher] / 100
				if potonganOngkir > maxCapVoucher[idxVoucher] {
					potonganOngkir = maxCapVoucher[idxVoucher]
				}
				ongkir -= potonganOngkir
			}
		} else if inputVoucher != "-" {
			fmt.Println("Kode voucher tidak ditemukan, transaksi dilanjutkan tanpa voucher.")
		}

		totalBayar := subtotal - potonganVoucher + ongkir

		fmt.Println("\n--- RINGKASAN PESANAN ---")
		for i := 0; i < 3; i++ {
			if keranjang[i] > 0 {
				fmt.Printf("- %d %s\n", keranjang[i], namaProduk[i])
			}
		}
		fmt.Println("Subtotal (Setelah Diskon Produk) : Rp", subtotal)
		fmt.Println("Potongan Voucher                 : Rp", potonganVoucher)
		fmt.Println("Ongkos Kirim                     : Rp", ongkir)
		fmt.Println("Total yang Harus Dibayar         : Rp", totalBayar)
		if cashback > 0 {
			fmt.Println("Estimasi Cashback Didapat        : Rp", cashback)
		}

		var konfirmasi string
		fmt.Print("\nKonfirmasi pembayaran? (y/n): ")
		fmt.Scan(&konfirmasi)

		if konfirmasi != "y" {
			fmt.Println("Pembelian dibatalkan.")
			continue
		}

		// Riwayat Transaksi
		if jumlahTransaksi < 50 {
			riwayatTransaksi[jumlahTransaksi] = totalBayar
			jumlahTransaksi++
		}
		fmt.Println("\n========== STRUK PEMBELIAN ==========")
		for i := 0; i < 3; i++ {
			if keranjang[i] > 0 {
				hargaSatuanNet := hargaProduk[i] - (hargaProduk[i] * diskonProduk[i] / 100)
				fmt.Printf("%s x%d \t: Rp%d\n", namaProduk[i], keranjang[i], hargaSatuanNet*keranjang[i])
			}
		}
		fmt.Println("-------------------------------------")
		fmt.Println("Hemat Diskon Produk :", totalDiskonProduk)
		fmt.Println("Subtotal            :", subtotal)
		fmt.Println("Potongan Voucher    :", potonganVoucher)
		fmt.Println("Ongkos Kirim        :", ongkir)
		fmt.Println("TOTAL BAYAR         :", totalBayar)
		if cashback > 0 {
			fmt.Println("BONUS CASHBACK      :", cashback, "(Masuk ke saldo akun)")
		}
		fmt.Println("=====================================")
		fmt.Println("Terima kasih sudah berbelanja!")
	}
}
