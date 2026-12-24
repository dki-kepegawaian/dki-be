package helpers

import (
	"testing"
	"time"
)

func TestTanggalWIB(t *testing.T) {
	for jam, mau := range map[string]string{
		"2026-12-21T16:59:59Z": "2026-12-21", // 23.59 WIB
		"2026-12-21T17:00:00Z": "2026-12-22", // 00.00 WIB
		"2026-12-21T23:59:59Z": "2026-12-22", // 06.59 WIB
		"2026-12-31T17:00:00Z": "2027-01-01", // nomor registrasi sudah memakai tahun baru
	} {
		now, _ := time.Parse(time.RFC3339, jam)
		isian, _ := time.Parse(time.DateOnly, mau)
		if got := TanggalWIB(now); !got.Equal(isian) {
			t.Errorf("TanggalWIB(%s) = %s, mau %s", jam, got.Format(time.DateOnly), mau)
		}
	}
}
