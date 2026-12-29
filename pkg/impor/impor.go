// Package impor membaca berkas .xlsx dari templat resmi dan memeriksa isinya per baris.
package impor

import (
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/xuri/excelize/v2"
)

const (
	maksUkuran = 10 << 20
	MaksBaris  = 20000
)

type (
	Request struct {
		Berkas *multipart.FileHeader `form:"berkas" binding:"required"`
		Simpan bool                  `form:"simpan"`
	}
	Galat struct {
		Baris   int    `json:"baris"`
		Lembar  string `json:"lembar"`
		Kolom   string `json:"kolom"`
		Nilai   string `json:"nilai"`
		Masalah string `json:"masalah"`
	}
	Response struct {
		NamaBerkas      string         `json:"nama_berkas"`
		TotalBaris      int            `json:"total_baris"`
		BarisValid      int            `json:"baris_valid"`
		BarisBermasalah int            `json:"baris_bermasalah"`
		PerLembar       map[string]int `json:"valid_per_lembar"`
		Galat           []Galat        `json:"galat"`
		Tersimpan       bool           `json:"tersimpan"`
	}
)

var statusPeg = map[string]string{
	"PNS": entities.StatusKepegawaianPNS, "PPPK": entities.StatusKepegawaianPPPK,
	"PPPK_PW": entities.StatusKepegawaianPPPKPW, "PPPK PW": entities.StatusKepegawaianPPPKPW,
	"PPPK PARUH WAKTU": entities.StatusKepegawaianPPPKPW, "KKI": entities.StatusKepegawaianKKI,
}

// StatusKepegawaian menerjemahkan tulisan di sel ("PPPK Paruh Waktu") ke kodenya; kosong bila tidak dikenal.
func StatusKepegawaian(s string) string {
	return statusPeg[strings.ToUpper(strings.Join(strings.Fields(s), " "))]
}

func NamaBerkas(berkas *multipart.FileHeader) string {
	return filepath.Base(strings.ReplaceAll(berkas.Filename, "\\", "/"))
}

// Buka memeriksa ukuran dan jenis berkas lalu membukanya; pemanggil wajib menutup hasilnya.
func Buka(berkas *multipart.FileHeader) (*excelize.File, error) {
	if berkas.Size > maksUkuran {
		return nil, utils.ErrBadRequest("ukuran berkas maksimal 10 MB")
	}
	if !strings.EqualFold(filepath.Ext(berkas.Filename), ".xlsx") {
		return nil, utils.ErrBadRequest("berkas harus spreadsheet .xlsx dari templat resmi")
	}

	src, err := berkas.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()
	f, err := excelize.OpenReader(src, excelize.Options{UnzipSizeLimit: 100 << 20, UnzipXMLSizeLimit: 50 << 20})
	if err != nil {
		return nil, utils.ErrBadRequest("berkas bukan spreadsheet .xlsx yang valid")
	}
	return f, nil
}

// Lembar adalah isi satu lembar: baris data (tanpa header) beserta nomor baris Excel-nya.
type Lembar struct {
	nama  string
	idx   map[string]int
	Baris [][]string
	Nomor []int
}

func (l Lembar) Sel(row []string, kolom string) string {
	i, ok := l.idx[kolom]
	if !ok || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

// BacaLembar membaca lembar baris demi baris dan hanya menyimpan kolom yang dipakai,
// supaya berkas yang direkayasa (sel di kolom jauh, jutaan baris) tidak menghabiskan memori.
// Kolom opsional yang tidak ada di berkas dibaca sebagai kosong.
func BacaLembar(f *excelize.File, nama string, kolom []string, opsional ...string) (Lembar, error) {
	l := Lembar{nama: nama, idx: map[string]int{}}
	rows, err := f.Rows(nama)
	if err != nil {
		return l, utils.ErrBadRequest("lembar " + nama + " tidak ditemukan; pakai templat resmi")
	}
	defer rows.Close()
	lebar, n := 0, 0
	for rows.Next() {
		n++
		if n > MaksBaris+1 {
			return l, utils.ErrBadRequest(fmt.Sprintf("maksimal %d baris per impor", MaksBaris))
		}
		row, err := rows.Columns(excelize.Options{RawCellValue: true})
		if err != nil {
			return l, utils.ErrBadRequest("lembar " + nama + " tidak bisa dibaca; pakai templat resmi")
		}
		if n == 1 {
			header := map[string]int{}
			for i, h := range row {
				header[strings.ToLower(strings.TrimSpace(h))] = i
			}
			for _, k := range kolom {
				i, ok := header[strings.ToLower(k)]
				if !ok && slices.Contains(opsional, k) {
					continue
				}
				if !ok {
					return l, utils.ErrBadRequest(fmt.Sprintf("kolom %q tidak ada di lembar %s; pakai templat resmi", k, nama))
				}
				l.idx[k] = i
				lebar = max(lebar, i+1)
			}
			continue
		}
		if len(row) > lebar {
			row = row[:lebar]
		}
		kosong := true
		for _, v := range row {
			if strings.TrimSpace(v) != "" {
				kosong = false
				break
			}
		}
		if kosong {
			continue
		}
		l.Baris = append(l.Baris, append([]string(nil), row...))
		l.Nomor = append(l.Nomor, n)
	}
	if n == 0 {
		return l, utils.ErrBadRequest("lembar " + nama + " kosong; pakai templat resmi")
	}
	return l, nil
}

// Pemeriksa mengumpulkan galat per baris.
type Pemeriksa struct {
	Galat []Galat
	salah map[string]bool // "lembar:baris"
}

func (p *Pemeriksa) Tambah(lembar string, baris int, kolom, nilai, masalah string) {
	p.Galat = append(p.Galat, Galat{Baris: baris, Lembar: lembar, Kolom: kolom, Nilai: nilai, Masalah: masalah})
	p.salah[fmt.Sprintf("%s:%d", lembar, baris)] = true
}

func (p *Pemeriksa) Valid(lembar string, baris int) bool {
	return !p.salah[fmt.Sprintf("%s:%d", lembar, baris)]
}

func PemeriksaBaru() *Pemeriksa { return &Pemeriksa{Galat: []Galat{}, salah: map[string]bool{}} }

func (p *Pemeriksa) JumlahSalah() int { return len(p.salah) }

// kunci: judul kolom "Tanggal Lahir" menjadi nama JSON "tanggal_lahir".
func kunci(judul string) string { return strings.ToLower(strings.ReplaceAll(judul, " ", "_")) }

// Isian mengembalikan sel yang terisi di baris ke-i dengan nama JSON sebagai kunci.
func (l Lembar) Isian(i int, kolom []string) map[string]string {
	isi := map[string]string{}
	for _, k := range kolom {
		if v := l.Sel(l.Baris[i], k); v != "" {
			isi[kunci(k)] = v
		}
	}
	return isi
}

// Periksa mengisi tujuan (dto formulir) dari isi, lalu memakai aturan binding yang sama dengan formulir.
func (p *Pemeriksa) Periksa(l Lembar, i int, kolom []string, isi map[string]string, tujuan any) error {
	b, err := json.Marshal(isi)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, tujuan); err != nil {
		return err
	}
	for _, g := range utils.GalatIsian(binding.Validator.ValidateStruct(tujuan)) {
		for _, k := range kolom {
			if kunci(k) == g.Kolom {
				p.Tambah(l.nama, l.Nomor[i], k, l.Sel(l.Baris[i], k), g.Pesan)
			}
		}
	}
	return nil
}

// Hasil merangkum pemeriksaan satu lembar.
func (p *Pemeriksa) Hasil(berkas *multipart.FileHeader, l Lembar) Response {
	total, salah := len(l.Baris), p.JumlahSalah()
	return Response{
		NamaBerkas: NamaBerkas(berkas), TotalBaris: total, BarisValid: total - salah, BarisBermasalah: salah,
		PerLembar: map[string]int{l.nama: total - salah}, Galat: p.Galat,
	}
}

// Templat membuat berkas satu lembar. Semua kolom berformat teks supaya nol di depan dan 18 digit
// NIP tidak rusak; pilihan menjadi dropdown di Excel.
func Templat(lembar string, kolom []string, pilihan map[string][]string, petunjuk []string) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	teks, err := f.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return nil, err
	}
	tebal, err := f.NewStyle(&excelize.Style{NumFmt: 49, Font: &excelize.Font{Bold: true}})
	if err != nil {
		return nil, err
	}
	if err := f.SetSheetName("Sheet1", lembar); err != nil {
		return nil, err
	}
	if err := f.SetSheetRow(lembar, "A1", &kolom); err != nil {
		return nil, err
	}
	akhir, err := excelize.ColumnNumberToName(len(kolom))
	if err != nil {
		return nil, err
	}
	if err := f.SetColStyle(lembar, "A:"+akhir, teks); err != nil {
		return nil, err
	}
	if err := f.SetColWidth(lembar, "A", akhir, 22); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(lembar, "A1", akhir+"1", tebal); err != nil {
		return nil, err
	}
	for i, k := range kolom {
		if len(pilihan[k]) == 0 {
			continue
		}
		col, _ := excelize.ColumnNumberToName(i + 1)
		dv := excelize.NewDataValidation(true)
		dv.Sqref = fmt.Sprintf("%s2:%s%d", col, col, MaksBaris+1)
		if err := dv.SetDropList(pilihan[k]); err != nil {
			return nil, err
		}
		if err := f.AddDataValidation(lembar, dv); err != nil {
			return nil, err
		}
	}
	if _, err := f.NewSheet("Petunjuk"); err != nil {
		return nil, err
	}
	for i, p := range petunjuk {
		if err := f.SetCellValue("Petunjuk", fmt.Sprintf("A%d", i+1), p); err != nil {
			return nil, err
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Tanggal menerima YYYY-MM-DD, DD/MM/YYYY, DD-MM-YYYY, atau nomor seri tanggal Excel.
func Tanggal(s string) (*time.Time, bool) {
	if s == "" {
		return nil, true
	}
	var t time.Time
	var err error
	if f, e := strconv.ParseFloat(s, 64); e == nil {
		t, err = excelize.ExcelDateToTime(f, false)
	} else {
		for _, layout := range []string{"2006-01-02", "02/01/2006", "02-01-2006"} {
			if t, err = time.Parse(layout, s); err == nil {
				break
			}
		}
	}
	if err != nil || t.Year() < 1940 || t.Year() > 2100 {
		return nil, false
	}
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return &t, true
}

func Unduh(ctx *gin.Context, data []byte, nama string) {
	ctx.Header("Content-Disposition", `attachment; filename="`+nama+`"`)
	ctx.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}
