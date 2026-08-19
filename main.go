package main

import "fmt"

// FUNCTION-FUNCTION BUAT POINTER

// function ini tukarkan dua angka, kita kirim alamatnya
// biar yang asli yang ketuker, bukan fotokopinya
func swap(a, b *int) {
	*a, *b = *b, *a
}

// function untuk tambahkan item baru ke dalam slice
// harus pakai pointer karena append() kadang bikin slice baru
// jadi kalo ga pakai pointer, slice aslinya ga ikut berubah
func updateSlice(s *[]string, newItem string) {
	*s = append(*s, newItem)
}

// function ini terima fotokopian nilainya
// jadi mau diubah apapun di dalam sini, yang asli tetap aman
func ubahNilai(x int) {
	x = 999
}

// function ini terima ALAMAT nilainya
// jadi kita langsung ubah yang asli
func ubahLewatPointer(x *int) {
	*x = 999
}

func main() {
	// BAGIAN 1: variabel — tipe data dasar

	// cara pertama: tulis lengkap tipenya
	var nama string = "Glennovian"
	var umur int = 20
	var ipk float64 = 3.75

	// cara kedua: pake := biar Go yang tebak tipenya sendiri
	aktif := true
	hobi := []string{"coding", "gaming", "membaca"}

	fmt.Println("=== DATA MAHASISWA ===")
	fmt.Println("Nama    :", nama)
	fmt.Println("Umur    :", umur)
	fmt.Println("IPK     :", ipk)
	fmt.Println("Aktif   :", aktif)
	fmt.Println("Hobi    :", hobi)

	// BAGIAN 2: Map — 

	// bikin map kosong: kuncinya string (nama), isinya int (nilai)
	nilaiMahasiswa := make(map[string]int)

	// masukin data satu-satu
	nilaiMahasiswa["Glennovian"] = 90
	nilaiMahasiswa["Budi"] = 85
	nilaiMahasiswa["Sari"] = 92
	nilaiMahasiswa["Dewi"] = 78

	fmt.Println("\n=== NILAI MAHASISWA ===")
	fmt.Println(nilaiMahasiswa)

	// cari nilai seseorang, sekalian cek orangnya ada atau engga
	nilai, ada := nilaiMahasiswa["Glennovian"]
	if ada {
		fmt.Println("\nNilai Glennovian:", nilai)
	} else {
		fmt.Println("\nGlennovian tidak ditemukan")
	}

	// coba cari orang yang ga ada di map
	nilai2, ada2 := nilaiMahasiswa["Andi"]
	if ada2 {
		fmt.Println("Nilai Andi:", nilai2)
	} else {
		fmt.Println("Andi tidak ditemukan")
	}

	// hapus data dari map
	fmt.Println("\nSebelum hapus Dewi:", nilaiMahasiswa)
	delete(nilaiMahasiswa, "Dewi")
	fmt.Println("Sesudah hapus Dewi:", nilaiMahasiswa)

	// jalan-jalan ke semua isi map satu per satu
	fmt.Println("\n=== DAFTAR LENGKAP ===")
	for nama, nilai := range nilaiMahasiswa {
		fmt.Printf("  %s: %d\n", nama, nilai)
	}

	// BAGIAN 3: Pointer — kirim alamat, bukan fotokopi

	// contoh 1: tukar dua angka pakai pointer
	fmt.Println("\n=== POINTER: SWAP ===")
	a, b := 10, 20
	fmt.Println("Sebelum swap: a =", a, ", b =", b)
	swap(&a, &b) // kita kirim alamat a dan b, bukan nilainya
	fmt.Println("Sesudah swap: a =", a, ", b =", b)

	// contoh 2: tambah item ke slice pakai pointer
	fmt.Println("\n=== POINTER: UPDATE SLICE ===")
	daftarNama := []string{"Glennovian", "Budi"}
	fmt.Println("Sebelum update:", daftarNama)
	updateSlice(&daftarNama, "Sari") // kirim alamat slice-nya
	fmt.Println("Sesudah update:", daftarNama)

	// contoh 3: bedanya kirim fotokopi vs kirim alamat
	fmt.Println("\n=== PERBANDINGAN: FOTOKOPI vs ALAMAT ASLI ===")
	angka := 42
	fmt.Println("Nilai awal:", angka)

	ubahNilai(angka) // kirim fotokopi, yang asli ga keubah
	fmt.Println("Setelah ubahNilai (fotokopi):", angka, "-> tidak berubah!")

	ubahLewatPointer(&angka) // kirim alamat, yang asli keubah
	fmt.Println("Setelah ubahLewatPointer (alamat):", angka, "-> berubah!")
}
