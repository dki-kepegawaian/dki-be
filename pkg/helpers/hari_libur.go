package helpers

import "time"

// HariLibur: libur nasional dan cuti bersama yang jatuh pada Senin–Jumat, urut tanggal.
// Sumber: SKB 3 Menteri 2026 (1497/2025, 2/2025, 5/2025) dan 2027 (1205/2026, 3/2026, 2/2026).
// Cuti bersama ikut dikecualikan karena tidak mengurangi cuti tahunan ASN.
// shortcut: hanya sampai 2027, tambahkan tahun berikutnya setelah SKB-nya terbit.
var HariLibur = []string{
	"2026-01-01", "2026-01-16", "2026-02-16", "2026-02-17", "2026-03-18", "2026-03-19",
	"2026-03-20", "2026-03-23", "2026-03-24", "2026-04-03", "2026-05-01", "2026-05-14",
	"2026-05-15", "2026-05-27", "2026-05-28", "2026-06-01", "2026-06-16", "2026-08-17",
	"2026-08-25", "2026-12-24", "2026-12-25",

	"2027-01-01", "2027-01-05", "2027-02-05", "2027-03-08", "2027-03-09", "2027-03-10",
	"2027-03-11", "2027-03-12", "2027-03-15", "2027-03-25", "2027-03-26", "2027-05-06",
	"2027-05-17", "2027-05-18", "2027-05-19", "2027-05-20", "2027-06-01", "2027-08-17",
	"2027-12-24",
}

var setLibur = func() map[string]bool {
	m := make(map[string]bool, len(HariLibur))
	for _, h := range HariLibur {
		m[h] = true
	}
	return m
}()

func hariKerja(d time.Time) bool {
	wd := d.Weekday()
	return wd != time.Saturday && wd != time.Sunday && !setLibur[d.Format("2006-01-02")]
}
