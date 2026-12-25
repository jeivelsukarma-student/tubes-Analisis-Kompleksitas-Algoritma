package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// struct untuk menyimpan data pasien
type Data struct {
	no       int
	skor     float64
	kategori int
}

// kategori skor 0 - 100, jadi ada 101
const K = 101

// ---------- COUNTING SORT ITERATIF ----------
func sortIteratif(data []Data) []Data {
	n := len(data)
	var count [K]int
	hasil := make([]Data, n)

	// langkah 1: hitung frekuensi tiap kategori
	for i := 0; i < n; i++ {
		count[data[i].kategori]++
	}

	// langkah 2: hitung kumulatif
	for i := 1; i < K; i++ {
		count[i] = count[i] + count[i-1]
	}

	// langkah 3: tempatkan data dari belakang supaya stabil
	for i := n - 1; i >= 0; i-- {
		x := data[i].kategori
		hasil[count[x]-1] = data[i]
		count[x]--
	}

	return hasil
}

// ---------- COUNTING SORT REKURSIF ----------
func hitungFrekuensi(data []Data, count *[K]int, i int) {
	// basis
	if i == len(data) {
		return
	}
	count[data[i].kategori]++
	hitungFrekuensi(data, count, i+1) // rekurens
}

func hitungKumulatif(count *[K]int, i int) {
	// basis
	if i == K {
		return
	}
	count[i] = count[i] + count[i-1]
	hitungKumulatif(count, i+1) // rekurens
}

func tempatkan(data []Data, hasil []Data, count *[K]int, i int) {
	// basis
	if i < 0 {
		return
	}
	x := data[i].kategori
	hasil[count[x]-1] = data[i]
	count[x]--
	tempatkan(data, hasil, count, i-1) // rekurens
}

func sortRekursif(data []Data) []Data {
	n := len(data)
	var count [K]int
	hasil := make([]Data, n)

	hitungFrekuensi(data, &count, 0)
	hitungKumulatif(&count, 1) // mulai dari indeks 1
	tempatkan(data, hasil, &count, n-1)

	return hasil
}

// ---------- BACA DATASET ----------
func bacaData() []Data {
	var data []Data

	file, err := os.Open("diabetes_dataset.csv")
	if err != nil {
		fmt.Println("File tidak bisa dibuka:", err)
		return data
	}
	defer file.Close()

	baris, err := csv.NewReader(file).ReadAll()
	if err != nil {
		fmt.Println("File tidak bisa dibaca:", err)
		return data
	}
	if len(baris) < 2 {
		fmt.Println("Dataset kosong")
		return data
	}

	// cari posisi kolom skor
	kolom := -1
	for i := 0; i < len(baris[0]); i++ {
		nama := strings.TrimSpace(strings.TrimPrefix(baris[0][i], "\ufeff"))
		if nama == "diabetes_risk_score" {
			kolom = i
		}
	}
	if kolom == -1 {
		fmt.Println("Kolom diabetes_risk_score tidak ditemukan")
		return data
	}

	// baris 0 adalah judul kolom, jadi mulai dari 1
	for i := 1; i < len(baris); i++ {
		skor, err := strconv.ParseFloat(strings.TrimSpace(baris[i][kolom]), 64)
		if err != nil || math.IsNaN(skor) || math.IsInf(skor, 0) {
			continue // lewati data yang rusak
		}

		kategori := int(math.Round(skor))
		if kategori < 0 {
			kategori = 0
		} else if kategori > 100 {
			kategori = 100
		}

		data = append(data, Data{i, skor, kategori})
	}

	return data
}

// ---------- TAMPILKAN DATA ----------
func cetak(peringkat int, d Data) {
	fmt.Printf("Peringkat %d | Data ke-%d | Skor: %.2f | Kategori: %d\n",
		peringkat, d.no, d.skor, d.kategori)
}

func tampilkan(hasil []Data) {
	n := len(hasil)
	batas := 20
	if n < batas {
		batas = n
	}

	fmt.Println("\n===== 20 SKOR RISIKO TERENDAH =====")
	for i := 0; i < batas; i++ {
		cetak(i+1, hasil[i])
	}

	fmt.Println("\n===== 20 SKOR RISIKO TERTINGGI =====")
	for i := 0; i < batas; i++ {
		cetak(i+1, hasil[n-1-i])
	}
}

// ---------- INPUT SIZE ----------
func inputUkuran(maks int) int {
	var n int
	fmt.Printf("Masukkan input size [1-%d]: ", maks)
	_, err := fmt.Scan(&n)
	if err != nil || n < 1 || n > maks {
		fmt.Println("Input size tidak valid!")
		return 0
	}
	return n
}

// ---------- PERBANDINGAN RUNNING TIME ----------
type Hasil struct {
	n        int
	iteratif float64 // ms
	rekursif float64 // ms
}

// diulang beberapa kali lalu dirata-rata supaya lebih stabil
func ukurWaktu(sort func([]Data) []Data, data []Data) float64 {
	const ulang = 50
	runtime.GC() // bersihkan memori dulu supaya pengukuran tidak terganggu
	mulai := time.Now()
	for i := 0; i < ulang; i++ {
		sort(data)
	}
	return float64(time.Since(mulai).Nanoseconds()) / ulang / 1e6
}

// acak = urutan asli, terbaik = sudah terurut, terburuk = terurut terbalik
func siapkanData(data []Data, skenario int) []Data {
	if skenario == 1 {
		return data
	}
	urut := sortIteratif(data)
	if skenario == 3 {
		for i, j := 0, len(urut)-1; i < j; i, j = i+1, j-1 {
			urut[i], urut[j] = urut[j], urut[i]
		}
	}
	return urut
}

func bandingkan(data []Data) []Hasil {
	maks := inputUkuran(len(data))
	if maks == 0 {
		return nil
	}
	var skenario int
	fmt.Print("Skenario (1=acak, 2=terbaik, 3=terburuk): ")
	_, err := fmt.Scan(&skenario)
	if err != nil || skenario < 1 || skenario > 3 {
		fmt.Println("Skenario tidak valid!")
		return nil
	}

	// ukuran uji: daftar di bawah yang lebih kecil dari maks, ditambah maks
	var ukuran []int
	for _, n := range []int{1, 10, 100, 1000, 10000, 50000} {
		if n < maks {
			ukuran = append(ukuran, n)
		}
	}
	ukuran = append(ukuran, maks)

	var tabel []Hasil
	fmt.Println("\n| Input size | Iteratif (ms) | Rekursif (ms) |")
	fmt.Println("|------------|---------------|---------------|")
	for _, n := range ukuran {
		sampel := siapkanData(data[:n], skenario)
		h := Hasil{n, ukurWaktu(sortIteratif, sampel), ukurWaktu(sortRekursif, sampel)}
		tabel = append(tabel, h)
		fmt.Printf("| %10d | %13.5f | %13.5f |\n", h.n, h.iteratif, h.rekursif)
	}
	simpanCSV(tabel)
	return tabel
}

// disimpan supaya bisa dibuat grafik garis dengan grafik.py
func simpanCSV(tabel []Hasil) {
	file, err := os.Create("hasil.csv")
	if err != nil {
		fmt.Println("Gagal menyimpan hasil:", err)
		return
	}
	defer file.Close()

	fmt.Fprintln(file, "n,iteratif,rekursif")
	for _, h := range tabel {
		fmt.Fprintf(file, "%d,%f,%f\n", h.n, h.iteratif, h.rekursif)
	}
}

// ---------- GRAFIK DI TERMINAL ----------
func grafik(tabel []Hasil) {
	if len(tabel) == 0 {
		fmt.Println("\nJalankan menu 2 dulu.")
		return
	}
	maks := 0.0
	for _, h := range tabel {
		maks = math.Max(maks, math.Max(h.iteratif, h.rekursif))
	}
	if maks == 0 {
		maks = 1
	}

	fmt.Println("\n===== GRAFIK RUNNING TIME (I = iteratif, R = rekursif) =====")
	for _, h := range tabel {
		fmt.Printf("n = %d\n", h.n)
		fmt.Printf("  I |%s %.5f ms\n", strings.Repeat("#", int(h.iteratif/maks*50)), h.iteratif)
		fmt.Printf("  R |%s %.5f ms\n", strings.Repeat("=", int(h.rekursif/maks*50)), h.rekursif)
	}
}

// ---------- MENU ALGORITMA ----------
func menuAlgoritma(data []Data) {
	var pilih int

	for {
		fmt.Println("\n===== PILIH ALGORITMA =====")
		fmt.Println("1. Counting Sort Iteratif")
		fmt.Println("2. Counting Sort Rekursif")
		fmt.Println("3. Kembali")
		fmt.Print("Pilih [1-3]: ")

		_, err := fmt.Scan(&pilih)
		if err != nil {
			fmt.Println("Input tidak valid!")
			return
		}

		if pilih == 3 {
			return
		}
		if pilih != 1 && pilih != 2 {
			fmt.Println("Pilihan tidak tersedia!")
			continue
		}

		n := inputUkuran(len(data))
		if n == 0 {
			continue
		}

		var hasil []Data
		mulai := time.Now()
		if pilih == 1 {
			hasil = sortIteratif(data[:n])
		} else {
			hasil = sortRekursif(data[:n])
		}
		waktu := time.Since(mulai)

		tampilkan(hasil)
		fmt.Println("\nJumlah data:", len(hasil))
		fmt.Println("Waktu eksekusi:", waktu)
	}
}

// ---------- PROGRAM UTAMA ----------
func main() {
	data := bacaData()
	if len(data) == 0 {
		fmt.Println("Tidak ada data yang bisa diproses")
		return
	}

	// cari skor minimum dan maksimum
	min := data[0].skor
	max := data[0].skor
	for i := 1; i < len(data); i++ {
		if data[i].skor < min {
			min = data[i].skor
		}
		if data[i].skor > max {
			max = data[i].skor
		}
	}

	fmt.Println("Jumlah data valid:", len(data))
	fmt.Printf("Skor minimum: %.2f\n", min)
	fmt.Printf("Skor maksimum: %.2f\n", max)

	var pilih int
	var tabel []Hasil
	for {
		fmt.Println("\n===== DIABETES RISK SORTING =====")
		fmt.Println("1. Jalankan Algoritma")
		fmt.Println("2. Perbandingan Running Time")
		fmt.Println("3. Visualisasi Grafik")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih menu [1-4]: ")

		_, err := fmt.Scan(&pilih)
		if err != nil {
			fmt.Println("Input tidak valid!")
			return
		}

		switch pilih {
		case 1:
			menuAlgoritma(data)
		case 2:
			tabel = bandingkan(data)
		case 3:
			grafik(tabel)
		case 4:
			fmt.Println("\nTerima kasih!")
			return
		default:
			fmt.Println("Pilihan tidak tersedia!")
		}
	}
}