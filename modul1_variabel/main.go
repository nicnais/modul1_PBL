package main

import "fmt"

func main() {
	// ---------------------------------------------------------
	// BAGIAN 1: Lima variabel dengan tipe berbeda
	// ---------------------------------------------------------
	// string
	var nama string = "Rangga"
	// int
	var umur int = 21
	// float64
	var ipk float64 = 3.75
	// bool
	var mahasiswaAktif bool = true
	// slice
	mataKuliah := []string{"Pemrograman Backend Lanjut", "Basis Data", "Jaringan Komputer"}

	fmt.Println("=== BAGIAN 1: Variabel dengan tipe berbeda ===")
	fmt.Printf("Nama            : %s\n", nama)
	fmt.Printf("Umur            : %d\n", umur)
	fmt.Printf("IPK             : %.2f\n", ipk)
	fmt.Printf("Status aktif    : %v\n", mahasiswaAktif)
	fmt.Printf("Mata kuliah     : %v\n", mataKuliah)

	// ---------------------------------------------------------
	// BAGIAN 2: Map untuk menyimpan data mahasiswa
	// key   = nama mahasiswa (string)
	// value = nilai mahasiswa (float64)
	// ---------------------------------------------------------
	fmt.Println("\n=== BAGIAN 2: Operasi Map ===")

	// Map WAJIB diinisialisasi dengan make() sebelum diisi,
	// beda dengan slice yang bisa langsung append ke slice kosong (nil).
	nilaiMahasiswa := make(map[string]float64)

	// 2a. Menambah data ke map
	nilaiMahasiswa["Sari"] = 88.5
	nilaiMahasiswa["Budi"] = 76.0
	nilaiMahasiswa["Dewi"] = 92.25
	fmt.Println("Setelah menambah data:", nilaiMahasiswa)

	// 2b. Membaca dengan pengecekan keberadaan (pola "comma ok")
	// value, ok := map[key]
	// ok bernilai true bila key ada di dalam map, false bila tidak.
	// Pola ini penting karena mengambil key yang tidak ada TIDAK
	// menyebabkan error, tapi hanya mengembalikan zero value (0 untuk float64),
	// sehingga kita perlu cara memastikan datanya memang ada.
	if nilai, ok := nilaiMahasiswa["Sari"]; ok {
		fmt.Printf("Nilai Sari ditemukan: %.2f\n", nilai)
	} else {
		fmt.Println("Sari belum punya nilai")
	}

	if nilai, ok := nilaiMahasiswa["Ahmad"]; ok {
		fmt.Printf("Nilai Ahmad ditemukan: %.2f\n", nilai)
	} else {
		fmt.Println("Ahmad belum punya nilai (key tidak ditemukan di map)")
	}

	// 2c. Menghapus data dari map
	delete(nilaiMahasiswa, "Budi")
	fmt.Println("Setelah menghapus 'Budi':", nilaiMahasiswa)

	// 2d. Menelusuri (iterasi) seluruh isi map
	// PENTING: urutan hasil iterasi map di Go TIDAK terjamin sama
	// setiap kali program dijalankan. Ini disengaja oleh Go untuk
	// mencegah orang bergantung pada urutan tertentu.
	fmt.Println("Menelusuri seluruh isi map:")
	for namaMhs, nilai := range nilaiMahasiswa {
		fmt.Printf("  - %s: %.2f\n", namaMhs, nilai)
	}
}
