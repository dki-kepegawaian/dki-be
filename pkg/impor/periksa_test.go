package impor

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

// Templat yang diisi harus terbaca lagi, dan aturan binding dto berlaku per kolom.
func TestTemplatBolakBalikDanPeriksa(t *testing.T) {
	kolom := []string{"NPSN", "Nama", "Tanggal Lahir"}
	b, err := Templat("Uji", kolom, map[string][]string{"Nama": {"A", "B"}}, []string{"Petunjuk"})
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	_ = f.SetSheetRow("Uji", "A2", &[]any{"01234567", "Ani", "1990-01-02"})
	_ = f.SetSheetRow("Uji", "A3", &[]any{"123", "", ""})
	l, err := BacaLembar(f, "Uji", kolom)
	if err != nil {
		t.Fatal(err)
	}
	type tujuan struct {
		NPSN         string `json:"npsn" binding:"required,number,len=8"`
		Nama         string `json:"nama" binding:"required"`
		TanggalLahir string `json:"tanggal_lahir" binding:"omitempty,datetime=2006-01-02"`
	}
	pm := PemeriksaBaru()
	var d [2]tujuan
	for i := range d {
		if err := pm.Periksa(l, i, kolom, l.Isian(i, kolom), &d[i]); err != nil {
			t.Fatal(err)
		}
	}
	if d[0] != (tujuan{"01234567", "Ani", "1990-01-02"}) || !pm.Valid("Uji", 2) {
		t.Fatalf("baris 2 = %+v, galat %+v", d[0], pm.Galat)
	}
	if len(pm.Galat) != 2 || pm.Valid("Uji", 3) || pm.Galat[0].Kolom != "NPSN" || pm.Galat[1].Kolom != "Nama" {
		t.Fatalf("galat = %+v", pm.Galat)
	}
}
