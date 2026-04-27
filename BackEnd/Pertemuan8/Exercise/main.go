package main

import "fmt"

type MataKuliah struct {
	NamaMK     string
	NamaDosen  string
	RuangKelas string
}
func (m MataKuliah) TampilkanInfo() {
	fmt.Println("Mata Kuliah:", m.NamaMK)
	fmt.Println("Dosen:", m.NamaDosen)
	fmt.Println("Ruangan:", m.RuangKelas)
}
func (m *MataKuliah) UpdateInfo(namaBaru, dosenBaru, ruangBaru string) {
	m.NamaMK = namaBaru
	m.NamaDosen = dosenBaru
	m.RuangKelas = ruangBaru
	fmt.Println("!!! Data berhasil diperbarui !!!")
}

func main() {
	mk := MataKuliah{
		NamaMK:     "Back End Development - A",
		NamaDosen:  "Enrico Djimesha",
		RuangKelas: "GA Lab 203",
	}
	mk.TampilkanInfo()
	mk.UpdateInfo("End Time Living - E", "Taliwongso, Edward", "East Hall A")
	mk.TampilkanInfo()
}