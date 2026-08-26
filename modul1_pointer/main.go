package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a
}

func updateSlice(s *[]string, newItem string) {
	*s = append(*s, newItem)
}

func swapByValue(a, b int) {
	a, b = b, a
	fmt.Printf("  (di dalam swapByValue -- hanya salinan lokal) a=%d, b=%d\n", a, b)
}

func main() {
	fmt.Println("=== Perbandingan Pass by Value vs Pass by Pointer ===")

	x, y := 1, 2
	fmt.Printf("Sebelum swapByValue: x=%d, y=%d\n", x, y)
	swapByValue(x, y)
	fmt.Printf("Sesudah swapByValue : x=%d, y=%d  <-- tetap sama, sebab hanya salinan yang ditukar\n\n", x, y)

	fmt.Printf("Sebelum swap (pointer): x=%d, y=%d\n", x, y)
	swap(&x, &y) // &x dan &y mengambil ALAMAT dari x dan y
	fmt.Printf("Sesudah swap (pointer) : x=%d, y=%d  <-- berubah, sebab function bekerja pada alamat aslinya\n\n", x, y)

	daftarBuah := []string{"apel", "jeruk"}
	fmt.Println("Sebelum updateSlice:", daftarBuah)
	updateSlice(&daftarBuah, "mangga")
	fmt.Println("Sesudah updateSlice :", daftarBuah)
}