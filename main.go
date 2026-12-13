package main

import (
	"fmt"
	"strings"
)

func main() {
	var hari, kegiatan, gombalGagalBerturut int
	var marah, senang, illfeel, suka, sedih int
	var aksi string
	var rank rune
	var gameOver, menang bool

	hari = 1
	marah = 0
	senang = 60
	illfeel = 0
	suka = 30
	sedih = 0
	gombalGagalBerturut = 0
	gameOver = false
	menang = false

	for hari = 1; hari <= 7; hari++ {
		if !gameOver && !menang {
			fmt.Printf("=== HARI KE-%d ===\n", hari)

			for kegiatan = 1; kegiatan <= 3; kegiatan++ {
				if !gameOver && !menang {
					fmt.Printf("Kegiatan ke-%d dari 3\n", kegiatan)
					fmt.Printf("Status -> Suka: %d | Senang: %d | Illfeel: %d | Marah: %d | Sedih: %d\n", suka, senang, illfeel, marah, sedih)
					fmt.Print("Pilih aksi (gombal / talk / cerita / cium): ")
					fmt.Scan(&aksi)
					aksi = strings.ToLower(aksi)

					if aksi == "gombal" {
						if suka >= 50 {
							suka += 15
							senang += 10
							illfeel -= 5
							marah -= 5
							sedih -= 5
							gombalGagalBerturut = 0
							fmt.Println("Wahh, Gombalannya manis banget!")
						} else {
							suka -= 10
							illfeel += 15
							senang -= 5
							gombalGagalBerturut++
							fmt.Println("Ewwwwww, Apasih?")

							if gombalGagalBerturut >= 3 {
								marah += 25
								fmt.Println("Dia mulai muak karena kamu gombal gagal terus!")
							}
						}
					} else if aksi == "talk" {
						gombalGagalBerturut = 0
						suka += 5
						senang += 5
						illfeel -= 3
						marah -= 3
						sedih -= 5
						fmt.Println("Wahh kamu orangnya asik banget diajak ngobrol!")
					} else if aksi == "cerita" {
						gombalGagalBerturut = 0
						if suka > 20 {
							suka += 10
							senang += 8
							illfeel -= 5
							marah -= 5
							sedih -= 8
							fmt.Println("Dia serius dengerin cerita kamu, makin deket nih!")
						} else {
							suka -= 5
							illfeel += 5
							fmt.Println("Dia kelihatan kurang tertarik dengerin cerita kamu...")
						}
					} else if aksi == "cium" {
						gombalGagalBerturut = 0
						if suka == 100 {
							senang = 100
							illfeel = 0
							marah = 0
							sedih = 0
							menang = true
							fmt.Println("Kamu berhasil menciumnya! Dia menerima perasaanmu!")
						} else {
							suka -= 35
							marah += 40
							illfeel += 20
							senang -= 20
							fmt.Println("PLAK!! Berani-beraninya kamu sebelum dia beneran suka!")
						}
					} else {
						fmt.Println("Pilihan tidak valid, kegiatan terbuang sia-sia!")
					}

					if suka > 100 {
						suka = 100
					}
					if suka < 0 {
						suka = 0
					}
					if senang > 100 {
						senang = 100
					}
					if senang < 0 {
						senang = 0
					}
					if illfeel > 100 {
						illfeel = 100
					}
					if illfeel < 0 {
						illfeel = 0
					}
					if marah > 100 {
						marah = 100
					}
					if marah < 0 {
						marah = 0
					}
					if sedih > 100 {
						sedih = 100
					}
					if sedih < 0 {
						sedih = 0
					}

					if illfeel >= 100 || marah >= 100 {
						gameOver = true
						fmt.Println("Dia sudah terlalu ilfeel/marah dan memblokir kontakmu!")
					}
				}
			}
		}
	}

	fmt.Println("=== HASIL AKHIR ===")
	if menang {
		rank = 'S'
		fmt.Println("GOOD ENDING: Selamat! Kalian resmi jadian!")
	} else if suka == 100 && !gameOver {
		rank = 'A'
		fmt.Println("GOOD ENDING: Suka dia sudah 100 di akhir hari ke-7, kalian jadian!")
	} else if suka >= 50 && !gameOver {
		rank = 'B'
		fmt.Println("FRIENDZONE ENDING: Waktu habis, kalian cuma dianggap teman dekat.")
	} else {
		rank = 'F'
		fmt.Println("BAD ENDING: Waktu habis atau dia sudah ilfeel/marah duluan. Coba lagi!")
	}

	fmt.Printf("Peringkat Akhir Kamu: %c\n", rank)
}
