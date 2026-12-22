package service

import (
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
)

func TestTingkatTanpaKelompok(t *testing.T) {
	a := entities.AnjabSekolah{
		Sekolah: &entities.Sekolah{Jenjang: "SMA"},
		Periode: &entities.AnjabPeriode{Beban: []entities.AnjabBeban{
			{Jenjang: "SMA", Mapel: "Koding", Tingkat: 10, JP: 2, Pilihan: true},
			{Jenjang: "SMA", Mapel: "Fisika", Tingkat: 11, JP: 5, Pilihan: true},
			{Jenjang: "SMA", Mapel: "Fisika", Tingkat: 12, JP: 5, Pilihan: true},
		}},
		Rombel: []entities.AnjabRombel{{Tingkat: 10, JumlahRombel: 8}, {Tingkat: 11, JumlahRombel: 8}, {Tingkat: 12}},
	}
	if got := tingkatTanpaKelompok(a); got != 11 {
		t.Errorf("kelas XI belum diisi, dapat %d", got)
	}
	a.Kelompok = []entities.AnjabKelompok{{Mapel: "Fisika", Tingkat: 11, Jumlah: 4}}
	if got := tingkatTanpaKelompok(a); got != 0 {
		t.Errorf("kelas X tidak wajib dan XII tanpa rombel, dapat %d", got)
	}
}
