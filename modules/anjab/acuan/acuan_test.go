package acuan

import (
	"fmt"
	"testing"
)

// Jumlah JP wajib per tahun harus sama dengan baris "Total JP" di Lampiran II.
func TestJumlahSesuaiTabel(t *testing.T) {
	cases := []struct {
		jenjang              string
		tingkat, minggu      int
		intra, total, kurang float64 // kurang: JP di tabel yang sengaja tidak dicantumkan (PKL)
	}{
		{"SMP", 7, 36, 1044, 1404, 0},
		{"SMP", 8, 36, 1044, 1404, 0},
		{"SMP", 9, 32, 928, 1248, 0},
		{"SMA", 10, 36, 1188, 1584, 0},
		{"SMA", 11, 36, 684, 828, 0},
		{"SMA", 12, 32, 608, 736, 0},
		{"SMK", 10, 36, 1476, 1656, 0},
		{"SMK", 11, 36, 1512, 1656, 0},   // termasuk mapel pilihan 144
		{"SMK", 12, 32, 1440, 1472, 736}, // termasuk mapel pilihan 64
	}
	for _, c := range cases {
		var intra, total float64
		for _, b := range Daftar() {
			if b.Jenjang != c.jenjang || b.Tingkat != c.tingkat || (b.Pilihan && b.Mapel != "Mata Pelajaran Pilihan") {
				continue
			}
			intra += b.Intra * float64(c.minggu)
			total += b.Total * float64(c.minggu)
		}
		if intra+c.kurang != c.intra || total+c.kurang != c.total {
			t.Errorf("%s %d = %v/%v, want %v/%v", c.jenjang, c.tingkat, intra+c.kurang, total+c.kurang, c.intra, c.total)
		}
	}
}

func TestTidakGanda(t *testing.T) {
	seen := map[string]bool{}
	for _, b := range Daftar() {
		k := fmt.Sprintf("%s|%s|%d", b.Jenjang, b.Mapel, b.Tingkat)
		if seen[k] || b.Total < b.Intra || b.Intra <= 0 {
			t.Errorf("baris acuan salah: %+v", b)
		}
		seen[k] = true
	}
}

// Form periode mengirim seluruh tabel sekaligus; batas PeriodeRequest.Beban adalah 600.
func TestMuatDalamSatuPeriode(t *testing.T) {
	if n := len(Daftar()); n > 500 {
		t.Errorf("%d baris acuan terlalu dekat dengan batas 600", n)
	}
}
