package service

import (
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
)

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
