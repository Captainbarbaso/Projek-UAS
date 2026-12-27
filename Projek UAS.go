package main

import "fmt"

func main() {

	var barang1, barang2, barang3, barang4, barang5 string
	var status1, status2, status3, status4, status5 bool

	var pilihan, nomor, j int
	var persentase float64

	barang1 = "Baju"
	barang2 = "Celana"
	barang3 = "Obat"
	barang4 = "Charger"
	barang5 = "Dompet"

	status1 = false
	status2 = false
	status3 = false
	status4 = false
	status5 = false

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
				fmt.Println("1.", barang1, "- Sudah dibawa")
			} else {
				fmt.Println("1.", barang1, "- Belum dibawa")
			}

			if status2 {
				fmt.Println("2.", barang2, "- Sudah dibawa")
			} else {
				fmt.Println("2.", barang2, "- Belum dibawa")
			}

			if status3 {
				fmt.Println("3.", barang3, "- Sudah dibawa")
			} else {
				fmt.Println("3.", barang3, "- Belum dibawa")
			}

			if status4 {
				fmt.Println("4.", barang4, "- Sudah dibawa")
			} else {
				fmt.Println("4.", barang4, "- Belum dibawa")
			}

			if status5 {
				fmt.Println("5.", barang5, "- Sudah dibawa")
			} else {
				fmt.Println("5.", barang5, "- Belum dibawa")
			}

		} else if pilihan == 2 {
			fmt.Println("\n=== PILIH BARANG ===")
			fmt.Println("1.", barang1)
			fmt.Println("2.", barang2)
			fmt.Println("3.", barang3)
			fmt.Println("4.", barang4)
			fmt.Println("5.", barang5)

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
			} else if nomor == 4 {
				status4 = true
				fmt.Println("Barang berhasil ditandai")
			} else if nomor == 5 {
				status5 = true
				fmt.Println("Barang berhasil ditandai")
			} else {
				fmt.Println("Nomor tidak valid")
			}

		} else if pilihan == 3 {
			fmt.Println("\n=== BARANG BELUM DIBAWA ===")

			if status1 == false {
				fmt.Println(barang1)
			}

			if status2 == false {
				fmt.Println(barang2)
			}

			if status3 == false {
				fmt.Println(barang3)
			}

			if status4 == false {
				fmt.Println(barang4)
			}

			if status5 == false {
				fmt.Println(barang5)
			}

			if status1 && status2 && status3 && status4 && status5 {
				fmt.Println("Semua barang sudah dibawa!")
			}

		} else if pilihan == 4 {
			j = 0

			fmt.Println("\n=== RINGKASAN PERSIAPAN ===")
			fmt.Println("Barang yang sudah dibawa:")

			if status1 {
				j = j + 1
				fmt.Println("- ", barang1)
			}

			if status2 {
				j = j + 1
				fmt.Println("- ", barang2)
			}

			if status3 {
				j = j + 1
				fmt.Println("- ", barang3)
			}

			if status4 {
				j = j + 1
				fmt.Println("- ", barang4)
			}

			if status5 {
				j = j + 1
				fmt.Println("- ", barang5)
			}

			if j == 0 {
				fmt.Println("Belum ada barang yang dibawa.")
			}

			persentase = (float64(j) / 5) * 100

			fmt.Println("\n=== RINGKASAN PERSIAPAN ===")
			fmt.Println("Jumlah barang dibawa:", j)
			fmt.Println("Jumlah barang belum dibawa:", 5-j)
			fmt.Println("Persentase persiapan:", persentase, "%")

		} else if pilihan == 5 {
			fmt.Println("Program selesai")
			break

		} else {
			fmt.Println("Pilihan tidak valid")
		}
	}
}
