package service

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
)

func TestBarisIdentitas(t *testing.T) {
	nip := "198706142010012015"
	for _, k := range []struct {
		p     entities.Pendidik
		mau   [2]string
		nihil bool
	}{
		{p: entities.Pendidik{NIP: &nip, NIKKI: "KKI-1"}, mau: [2]string{"NIP", "19870614 201001 2 015"}},
		{p: entities.Pendidik{NIKKI: "KKI-1"}, mau: [2]string{"NIKKI", "KKI-1"}},
		{p: entities.Pendidik{}, nihil: true},
	} {
		got := barisIdentitas(&k.p)
		if k.nihil != (got == nil) || (got != nil && *got != k.mau) {
			t.Errorf("barisIdentitas(%+v) = %v", k.p, got)
		}
	}
}

func TestRenderWord(t *testing.T) {
	data, err := renderWord(entities.Surat{
		Jenis: entities.SuratJenisAktifMengajar, Nomor: "0001/PK.01.02/2026", Perihal: "Uji <a> & \"b\"",
		Keterangan: "Baris satu\nBaris dua", TanggalSurat: time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC),
		Pendidik: &entities.Pendidik{Nama: "Siti Nur'aini, S.Pd."},
	})
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	f, err := z.Open("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	var teks strings.Builder
	d := xml.NewDecoder(f)
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if c, ok := tok.(xml.CharData); ok {
			teks.Write(c)
		}
	}
	for _, mau := range []string{"0001/PK.01.02/2026", `Uji <a> & "b"`, "Siti Nur'aini, S.Pd.", "Baris dua", "Jakarta, 23 Desember 2026"} {
		if !strings.Contains(teks.String(), mau) {
			t.Errorf("teks %q tidak ada di dokumen", mau)
		}
	}
}
