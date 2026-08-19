package main

import "fmt"

func main() {
	// BAGIAN 1: Deklarasi 5 variabel tipe berbeda

	// Cara 1: var namaVariabel tipe = nilai
	var nama string = "Glennovian"
	var umur int = 20
	var ipk float64 = 3.75

	// Cara 2: short declaration dengan :=
	aktif := true
	hobi := []string{"coding", "gaming", "fotografi"}

	fmt.Println("=== DATA MAHASISWA ===")
	fmt.Println("Nama    :", nama)
	fmt.Println("Umur    :", umur)
	fmt.Println("IPK     :", ipk)
	fmt.Println("Aktif   :", aktif)
	fmt.Println("Hobi    :", hobi)

	// BAGIAN 2: Map mahasiswa (nama -> nilai)

	// make(map[tipeKey]tipeValue) -> bikin map kosong
	nilaiMahasiswa := make(map[string]int)

	// Menambah data ke map ---
	nilaiMahasiswa["Glennovian"] = 90
	nilaiMahasiswa["Budi"] = 85
	nilaiMahasiswa["Sari"] = 92
	nilaiMahasiswa["Dewi"] = 78

	fmt.Println("\n=== NILAI MAHASISWA ===")
	fmt.Println(nilaiMahasiswa)

	// Membaca dengan pengecekan keberadaan ---
	// Struktur pola: value, ada := map[key]
	// ada = true kalau key-nya ada, false kalau tidak
	nilai, ada := nilaiMahasiswa["Glennovian"]
	if ada {
		fmt.Println("\nNilai Glennovian:", nilai)
	} else {
		fmt.Println("\nGlennovian tidak ditemukan")
	}

	// Coba cari yang tidak ada
	nilai2, ada2 := nilaiMahasiswa["Andi"]
	if ada2 {
		fmt.Println("Nilai Andi:", nilai2)
	} else {
		fmt.Println("Andi tidak ditemukan")
	}

	// Menghapus data dari map ---
	fmt.Println("\nSebelum hapus Dewi:", nilaiMahasiswa)
	delete(nilaiMahasiswa, "Dewi")
	fmt.Println("Sesudah hapus Dewi:", nilaiMahasiswa)

	// Menelusuri seluruh isi map ---
	fmt.Println("\n=== DAFTAR LENGKAP ===")
	for nama, nilai := range nilaiMahasiswa {
		fmt.Printf("  %s: %d\n", nama, nilai)
	}
}
