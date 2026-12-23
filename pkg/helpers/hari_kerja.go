package helpers

import "time"

// HariKerja menghitung hari kerja dari mulai sampai selesai (inklusif): Senin–Jumat di luar
// libur nasional dan cuti bersama.
func HariKerja(mulai, selesai time.Time) int {
	if selesai.Before(mulai) {
		return 0
	}
	n := 0
	for d := mulai; !d.After(selesai); d = d.AddDate(0, 0, 1) {
		if hariKerja(d) {
			n++
		}
	}
	return n
}

// TambahHariKerja mengembalikan tanggal n hari kerja setelah t.
func TambahHariKerja(t time.Time, n int) time.Time {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	for n > 0 {
		d = d.AddDate(0, 0, 1)
		if hariKerja(d) {
			n--
		}
	}
	return d
}

// BatasLewat mengembalikan tanggal terakhir yang sudah lewat lebih dari n hari kerja pada t.
func BatasLewat(t time.Time, n int) time.Time {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	for n >= 0 {
		if hariKerja(d) {
			n--
		}
		d = d.AddDate(0, 0, -1)
	}
	return d
}
