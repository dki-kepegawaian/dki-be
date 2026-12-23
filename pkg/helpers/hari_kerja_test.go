package helpers

import (
	"testing"
	"time"
)

func tgl(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

func TestHariKerja(t *testing.T) {
	cases := []struct {
		name           string
		mulai, selesai string
		want           int
	}{
		{"Senin-Jumat (contoh C1)", "2026-11-02", "2026-11-06", 5},
		{"melewati akhir pekan", "2026-10-28", "2026-11-06", 8},
		{"satu hari kerja", "2026-11-03", "2026-11-03", 1},
		{"Sabtu-Minggu saja", "2026-11-07", "2026-11-08", 0},
		{"17 Agustus tidak dihitung", "2027-08-16", "2027-08-18", 2},
		{"hanya libur nasional", "2027-08-17", "2027-08-17", 0},
		{"cuti bersama Idulfitri", "2027-03-08", "2027-03-16", 1},
		{"selesai sebelum mulai", "2026-11-06", "2026-11-02", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := HariKerja(tgl(c.mulai), tgl(c.selesai)); got != c.want {
				t.Fatalf("HariKerja(%s, %s) = %d, want %d", c.mulai, c.selesai, got, c.want)
			}
		})
	}
}

func TestTambahHariKerja(t *testing.T) {
	cases := []struct {
		dari string
		n    int
		want string
	}{
		{"2026-11-02", 2, "2026-11-04"}, // Senin + 2 = Rabu
		{"2026-11-06", 1, "2026-11-09"}, // Jumat + 1 = Senin
		{"2026-11-07", 1, "2026-11-09"}, // Sabtu + 1 = Senin
		{"2026-11-02", 0, "2026-11-02"},
		{"2026-12-23", 1, "2026-12-28"}, // lewat Natal, cuti bersama, akhir pekan
	}
	for _, c := range cases {
		if got := TambahHariKerja(tgl(c.dari), c.n).Format("2006-01-02"); got != c.want {
			t.Fatalf("TambahHariKerja(%s, %d) = %s, want %s", c.dari, c.n, got, c.want)
		}
	}
}

func TestBatasLewat(t *testing.T) {
	for _, c := range []struct {
		hari string
		n    int
		want string
	}{
		{"2026-11-13", 5, "2026-11-05"}, // Jumat: 6-13 Nov = 6 hari kerja
		{"2026-11-15", 5, "2026-11-05"}, // Minggu: sama seperti Jumat
		{"2026-12-28", 0, "2026-12-27"},
	} {
		got := BatasLewat(tgl(c.hari), c.n)
		if got.Format("2006-01-02") != c.want {
			t.Fatalf("BatasLewat(%s, %d) = %s, want %s", c.hari, c.n, got.Format("2006-01-02"), c.want)
		}
	}
}
