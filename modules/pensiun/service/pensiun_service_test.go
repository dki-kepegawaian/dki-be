package service

import (
	"testing"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
)

func TestTanggalWIB(t *testing.T) {
	for jam, mau := range map[string]string{
		"2026-12-21T16:59:59Z": "2026-12-21", // 23.59 WIB
		"2026-12-21T17:00:00Z": "2026-12-22", // 00.00 WIB
		"2026-12-21T23:59:59Z": "2026-12-22", // 06.59 WIB
	} {
		now, _ := time.Parse(time.RFC3339, jam)
		got := tanggalWIB(now)
		if got.Format(tglFormat) != mau {
			t.Errorf("tanggalWIB(%s) = %s, mau %s", jam, got.Format(tglFormat), mau)
		}
		if isian, _ := time.Parse(tglFormat, mau); isian.After(got) {
			t.Errorf("%s: tanggal hari ini dianggap masa depan", jam)
		}
	}
}

func TestBerkasSesuaiStatusNikah(t *testing.T) {
	for status, c := range map[string]struct {
		jumlah     int
		ada, tidak []string
	}{
		"":                   {14, []string{"akta_nikah", "karsu_karis"}, nil},
		"menikah":            {14, []string{"akta_nikah", "karsu_karis"}, []string{"sp_belum_menikah", "akta_cerai"}},
		"belum_menikah":      {13, []string{"sp_belum_menikah"}, []string{"akta_nikah", "karsu_karis"}},
		"cerai":              {13, []string{"akta_cerai"}, []string{"akta_nikah", "karsu_karis"}},
		"pasangan_meninggal": {14, []string{"akta_nikah", "akta_kematian_pasangan"}, []string{"karsu_karis"}},
	} {
		daftar := entities.PensiunBerkasUntuk(status)
		kode := map[string]bool{}
		for _, j := range daftar {
			kode[j.Kode] = true
		}
		if len(daftar) != c.jumlah || len(kode) != c.jumlah {
			t.Errorf("%q: %d berkas, mau %d", status, len(daftar), c.jumlah)
		}
		for _, k := range c.ada {
			if !kode[k] {
				t.Errorf("%q: %s seharusnya wajib", status, k)
			}
		}
		for _, k := range c.tidak {
			if kode[k] {
				t.Errorf("%q: %s seharusnya tidak diminta", status, k)
			}
		}
	}
}
