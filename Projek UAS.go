package main

import "fmt"

func main() {
	var barang1, barang2, barang3 string
	var status1, status2, status3 bool
	var kategori1, kategori2, kategori3 rune
	var pilihan, nomor, j int
	var p float64

	barang1, barang2, barang3 = "Baju", "Celana", "Charger"
	kategori1, kategori2, kategori3 = 'P', 'P', 'E'
	status1, status2, status3 = false, false, false

	for {
		fmt.Println("\n=== MENU CHECKLIST BARANG ===")
		fmt.Println("1. Tampilkan semua barang")
		fmt.Println("2. Tandai barang sudah dibawa")
		fmt.Println("3. Tampilkan barang belum dibawa")
		fmt.Println("4. Tampilkan ringkasan")
		fmt.Println("5. Keluar")
		fmt.Print("Masukkan pilihan: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			fmt.Println("\n=== DAFTAR BARANG ===")

			if status1 {
				fmt.Println("1.", barang1, string(kategori1), "- Sudah dibawa")
			} else {
				fmt.Println("1.", barang1, string(kategori1), "- Belum dibawa")
			}

			if status2 {
				fmt.Println("2.", barang2, string(kategori2), "- Sudah dibawa")
			} else {
				fmt.Println("2.", barang2, string(kategori2), "- Belum dibawa")
			}

			if status3 {
				fmt.Println("3.", barang3, string(kategori3), "- Sudah dibawa")
			} else {
				fmt.Println("3.", barang3, string(kategori3), "- Belum dibawa")
			}

		} else if pilihan == 2 {
			fmt.Println("\n=== PILIH BARANG ===")
			fmt.Println("1.", barang1)
			fmt.Println("2.", barang2)
			fmt.Println("3.", barang3)

			fmt.Print("Masukkan nomor barang: ")
			fmt.Scan(&nomor)

			if nomor == 1 {
				status1 = true
				fmt.Println("Barang berhasil ditandai")
			} else if nomor == 2 {
				status2 = true
				fmt.Println("Barang berhasil ditandai")
			} else if nomor == 3 {
				status3 = true
				fmt.Println("Barang berhasil ditandai")
			} else {
				fmt.Println("Nomor tidak valid")
			}

		} else if pilihan == 3 {
			fmt.Println("\n=== BARANG BELUM DIBAWA ===")

			if !status1 {
				fmt.Println(barang1)
			}
			if !status2 {
				fmt.Println(barang2)
			}
			if !status3 {
				fmt.Println(barang3)
			}

			if status1 && status2 && status3 {
				fmt.Println("Semua barang sudah dibawa!")
			}

		} else if pilihan == 4 {
			j = 0

			fmt.Println("\n=== BARANG YANG SUDAH DIBAWA ===")

			if status1 {
				j = j + 1
				fmt.Println(barang1)
			}
			if status2 {
				j = j + 1
				fmt.Println(barang2)
			}
			if status3 {
				j = j + 1
				fmt.Println(barang3)
			}

			if j == 0 {
				fmt.Println("Belum ada barang yang dibawa.")
			}

			p = (float64(j) / 3) * 100

			fmt.Println("\n=== RINGKASAN PERSIAPAN ===")
			fmt.Println("Jumlah barang dibawa:", j)
			fmt.Println("Jumlah barang belum dibawa:", 3-j)
			fmt.Println("Persentase persiapan:", p, "%")

		} else if pilihan == 5 {
			fmt.Println("Program selesai")
			break

		} else {
			fmt.Println("Pilihan tidak valid")
		}
	}
}
