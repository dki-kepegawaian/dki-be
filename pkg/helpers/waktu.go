package helpers

import "time"

// WIB memakai zona tetap supaya tidak bergantung pada tzdata atau zona waktu server (UTC).
var WIB = time.FixedZone("WIB", 7*3600)

// TanggalWIB adalah tanggal kalender WIB dari t, sebagai tengah malam UTC supaya sebanding
// dengan tanggal isian hasil time.Parse.
func TanggalWIB(t time.Time) time.Time {
	t = t.In(WIB)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// HariIni adalah tanggal hari ini menurut WIB.
func HariIni() time.Time { return TanggalWIB(time.Now()) }
