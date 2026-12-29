package impor

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

const lembarUji = "Sekolah"

var kolomUji = []string{"NPSN", "Nama Sekolah", "Jenjang", "Kecamatan"}

// buku membuat .xlsx satu lembar "Sekolah" lewat StreamWriter (hemat memori di sisi tes).
func buku(t *testing.T, isi func(sw *excelize.StreamWriter)) *excelize.File {
	t.Helper()
	f := excelize.NewFile()
	if _, err := f.NewSheet(lembarUji); err != nil {
		t.Fatal(err)
	}
	sw, err := f.NewStreamWriter(lembarUji)
	if err != nil {
		t.Fatal(err)
	}
	header := make([]any, len(kolomUji))
	for i, k := range kolomUji {
		header[i] = k
	}
	if err := sw.SetRow("A1", header); err != nil {
		t.Fatal(err)
	}
	isi(sw)
	if err := sw.Flush(); err != nil {
		t.Fatal(err)
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	out, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { out.Close() })
	return out
}

func TestKolomOpsionalBolehTidakAda(t *testing.T) {
	f := buku(t, func(sw *excelize.StreamWriter) {
		_ = sw.SetRow("A2", []any{"20101045", "SMP Negeri 45", "SMP", "Kebon Jeruk"})
	})
	kolom := append(append([]string{}, kolomUji...), "Kategori")
	if _, err := BacaLembar(f, lembarUji, kolom); err == nil {
		t.Error("kolom wajib yang hilang harus ditolak")
	}
	l, err := BacaLembar(f, lembarUji, kolom, "Kategori")
	if err != nil {
		t.Fatal(err)
	}
	if v := l.Sel(l.Baris[0], "Kategori"); v != "" {
		t.Errorf("Kategori = %q, mau kosong", v)
	}
	if v := l.Isian(0, kolom)["npsn"]; v != "20101045" {
		t.Errorf("npsn = %q", v)
	}
}

func TestBacaLembarBiasa(t *testing.T) {
	f := buku(t, func(sw *excelize.StreamWriter) {
		_ = sw.SetRow("A2", []any{"20101045", " SMP Negeri 45 ", "SMP", "Kebon Jeruk"})
		_ = sw.SetRow("A4", []any{"20101436", "SD Negeri Rawa Buaya 09", "SD", "Cengkareng"})
	})
	l, err := BacaLembar(f, lembarUji, kolomUji)
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Baris) != 2 || l.Nomor[0] != 2 || l.Nomor[1] != 4 {
		t.Fatalf("baris=%d nomor=%v, mau 2 baris bernomor 2 dan 4", len(l.Baris), l.Nomor)
	}
	if got := l.Sel(l.Baris[0], "Nama Sekolah"); got != "SMP Negeri 45" {
		t.Fatalf("Nama Sekolah = %q", got)
	}
}

// Sel di kolom terakhir (XFD) membuat excelize mengisi baris sampai 16.384 elemen.
// Yang disimpan harus tetap selebar kolom templat saja.
func TestBacaLembarSelKolomJauhTidakDisimpan(t *testing.T) {
	f := buku(t, func(sw *excelize.StreamWriter) {
		lebar := make([]any, 16384)
		lebar[0], lebar[1], lebar[2], lebar[3], lebar[16383] = "20101045", "SMP Negeri 45", "SMP", "Kebon Jeruk", 1
		_ = sw.SetRow("A2", lebar)
		for i := 3; i <= 300; i++ { // baris yang hanya berisi sel XFD: dianggap kosong
			c, _ := excelize.CoordinatesToCellName(16384, i)
			_ = sw.SetRow(c, []any{1})
		}
	})
	l, err := BacaLembar(f, lembarUji, kolomUji)
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Baris) != 1 {
		t.Fatalf("baris tersimpan = %d, mau 1", len(l.Baris))
	}
	if n := cap(l.Baris[0]); n > len(kolomUji) {
		t.Fatalf("kapasitas baris tersimpan = %d, mau <= %d", n, len(kolomUji))
	}
}

func TestBacaLembarBerhentiDiBatasBaris(t *testing.T) {
	f := buku(t, func(sw *excelize.StreamWriter) {
		for i := 2; i <= MaksBaris+50; i++ {
			c, _ := excelize.CoordinatesToCellName(1, i)
			_ = sw.SetRow(c, []any{"x"})
		}
	})
	_, err := BacaLembar(f, lembarUji, kolomUji)
	if err == nil || !strings.Contains(err.Error(), "maksimal") {
		t.Fatalf("err = %v, mau galat batas baris", err)
	}
}
