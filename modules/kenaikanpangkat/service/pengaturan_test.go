package service

import (
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/modules/kenaikanpangkat/dto"
)

func TestSusunSyarat(t *testing.T) {
	berkas := dto.SyaratRequest{Kode: "pak", Label: "PAK terbaru", Tipe: entities.KPTipeBerkas, Wajib: true}
	out, err := susunSyarat([]dto.SyaratRequest{
		{Label: "PAK", Tipe: entities.KPTipeAngka}, // kode "pak" sudah milik persyaratan lama
		berkas,
		{Kode: "ngarang", Label: "Angka Kredit", Tipe: entities.KPTipeAngka, Wajib: true},
	}, entities.KPSyaratBawaan)
	if err != nil {
		t.Fatal(err)
	}
	if out[0].Kode != "pak_2" || out[1].Kode != "pak" || out[1].Label != "PAK terbaru" || out[2].Kode != "angka_kredit" {
		t.Errorf("kode = %+v", out)
	}
	for nama, req := range map[string][]dto.SyaratRequest{
		"tanpa berkas wajib": {{Label: "Angka Kredit", Tipe: entities.KPTipeAngka, Wajib: true}},
		"label ganda":        {berkas, {Label: "pak TERBARU", Tipe: entities.KPTipeTeks}},
		"kode ganda":         {berkas, {Kode: "pak", Label: "Lain", Tipe: entities.KPTipeTeks}},
		"label kosong":       {berkas, {Label: "  ", Tipe: entities.KPTipeTeks}},
	} {
		if _, err := susunSyarat(req, entities.KPSyaratBawaan); err == nil {
			t.Errorf("%s harus ditolak", nama)
		}
	}
}

func TestCekIsian(t *testing.T) {
	syarat := []entities.KPSyarat{
		{Kode: "pak", Label: "PAK", Tipe: entities.KPTipeBerkas, Wajib: true},
		{Kode: "angka", Label: "Angka kredit", Tipe: entities.KPTipeAngka, Wajib: true},
		{Kode: "tgl", Label: "Tanggal", Tipe: entities.KPTipeTanggal},
	}
	for nama, c := range map[string]struct {
		isian map[string]string
		ok    bool
	}{
		"lengkap":         {map[string]string{"angka": " 150,5 ", "tgl": "2026-12-01"}, true},
		"opsional kosong": {map[string]string{"angka": "150", "tgl": ""}, true},
		"wajib kosong":    {map[string]string{"tgl": "2026-12-01"}, false},
		"bukan angka":     {map[string]string{"angka": "seratus"}, false},
		"bukan tanggal":   {map[string]string{"angka": "1", "tgl": "besok"}, false},
		"tidak dikenal":   {map[string]string{"angka": "1", "lain": "x"}, false},
		"berkas di isian": {map[string]string{"angka": "1", "pak": "x"}, false},
	} {
		if _, err := cekIsian(c.isian, syarat); (err == nil) != c.ok {
			t.Errorf("%s: err = %v", nama, err)
		}
	}
}
