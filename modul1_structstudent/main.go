package main

import "fmt"

type Student struct {
	ID       int
	Name     string
	Grade    float64
	IsActive bool
}

func (s Student) GetInfo() string {
	status := "tidak aktif"
	if s.IsActive {
		status = "aktif"
	}
	return fmt.Sprintf("[%d] %s - nilai: %.2f - status: %s", s.ID, s.Name, s.Grade, status)
}

func (s *Student) UpdateGrade(grade float64) {
	s.Grade = grade
}

func (s *Student) Activate() {
	s.IsActive = true
}

func (s *Student) Deactivate() {
	s.IsActive = false
}

func main() {
	student1 := Student{
		ID:       1,
		Name:     "Sari",
		Grade:    0,
		IsActive: false,
	}

	fmt.Println("Data awal   :", student1.GetInfo())

	student1.UpdateGrade(88.5)
	student1.Activate()

	fmt.Println("Setelah update:", student1.GetInfo())

	student1.Deactivate()
	fmt.Println("Setelah nonaktif:", student1.GetInfo())

	fmt.Println("\n=== Bukti value receiver vs pointer receiver ===")
	student2 := Student{ID: 2, Name: "Budi", Grade: 70, IsActive: true}
	_ = student2.GetInfo() // hanya membaca, tidak mengubah apa pun
	fmt.Println("student2 sebelum coba diubah lewat value receiver:", student2)

}