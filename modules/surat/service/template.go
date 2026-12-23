package service

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/go-pdf/fpdf"
)

// template satu jenis surat. Teks boleh memuat placeholder {penanda_tangan},
// {nama}, {unit_kerja}, dan {perihal}; isian "keterangan" dari form disisipkan
// apa adanya di antara data pegawai dan penutup.
type template struct {
	Label     string
	Deskripsi string
	Judul     string
	Berkas    string // awalan nama file PDF
	Pembuka   string
	Penutup   string
}

// Urutan dan teks label/deskripsi mengikuti S1 Figma.
var urutanJenis = []string{
	entities.SuratJenisTunjangan,
	entities.SuratJenisAktifMengajar,
	entities.SuratJenisPengantarKenaikanPangkat,
	entities.SuratJenisIzinCuti,
	entities.SuratJenisPengantarPensiun,
}

var templates = map[string]template{
	entities.SuratJenisTunjangan: {
		Label:     "Surat keterangan tunjangan",
		Deskripsi: "Keterangan untuk pengurusan tunjangan profesi atau tunjangan lain guru.",
		Judul:     "SURAT KETERANGAN",
		Berkas:    "SK_Tunjangan",
		Pembuka:   "Yang bertanda tangan di bawah ini, {penanda_tangan}, menerangkan bahwa:",
		Penutup:   "Demikian surat keterangan ini dibuat untuk pengurusan tunjangan dan dipergunakan sebagaimana mestinya.",
	},
	entities.SuratJenisAktifMengajar: {
		Label:     "Surat keterangan aktif mengajar",
		Deskripsi: "Menerangkan guru aktif mengajar di satuan pendidikan tertentu.",
		Judul:     "SURAT KETERANGAN",
		Berkas:    "SK_Aktif_Mengajar",
		Pembuka:   "Yang bertanda tangan di bawah ini, {penanda_tangan}, menerangkan bahwa:",
		Penutup:   "Demikian surat keterangan ini dibuat untuk dipergunakan sebagaimana mestinya.",
	},
	entities.SuratJenisPengantarKenaikanPangkat: {
		Label:     "Surat pengantar kenaikan pangkat",
		Deskripsi: "Pengantar usulan kenaikan pangkat ke BKD Provinsi DKI Jakarta.",
		Judul:     "SURAT PENGANTAR",
		Berkas:    "Pengantar_KP",
		Pembuka:   "Bersama ini {penanda_tangan} menyampaikan usulan kenaikan pangkat pegawai berikut kepada Kepala Badan Kepegawaian Daerah Provinsi DKI Jakarta:",
		Penutup:   "Demikian surat pengantar ini disampaikan untuk diproses lebih lanjut. Atas perhatiannya diucapkan terima kasih.",
	},
	entities.SuratJenisIzinCuti: {
		Label:     "Surat izin cuti",
		Deskripsi: "Izin cuti guru berdasarkan pengajuan cuti yang disetujui.",
		Judul:     "SURAT IZIN CUTI",
		Berkas:    "Izin_Cuti",
		Pembuka:   "Yang bertanda tangan di bawah ini, {penanda_tangan}, memberikan izin cuti kepada:",
		Penutup:   "Demikian surat izin cuti ini dibuat untuk dipergunakan sebagaimana mestinya.",
	},
	entities.SuratJenisPengantarPensiun: {
		Label:     "Surat pengantar pensiun",
		Deskripsi: "Pengantar usulan pensiun guru ke BKD Provinsi DKI Jakarta.",
		Judul:     "SURAT PENGANTAR",
		Berkas:    "Pengantar_Pensiun",
		Pembuka:   "Bersama ini {penanda_tangan} menyampaikan usulan pensiun pegawai berikut kepada Kepala Badan Kepegawaian Daerah Provinsi DKI Jakarta:",
		Penutup:   "Demikian surat pengantar ini disampaikan untuk diproses lebih lanjut. Atas perhatiannya diucapkan terima kasih.",
	},
}

var namaBulan = [...]string{"", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember"}

func tanggalIndonesia(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), namaBulan[t.Month()], t.Year())
}

// kop dan penandaTangan diturunkan dari Sudin sekolah si pendidik.
func kop(sudin *entities.Sudin) string {
	if sudin == nil {
		return "Suku Dinas Pendidikan"
	}
	return "Suku Dinas Pendidikan Kota Administrasi " + sudin.Nama
}

func penandaTangan(sudin *entities.Sudin) string {
	return "Kepala " + kop(sudin)
}

// barisIdentitas: NIP; tanpa NIP (mis. guru KKI) memakai NIKKI; tanpa keduanya nil.
func barisIdentitas(p *entities.Pendidik) *[2]string {
	if p.NIP != nil && *p.NIP != "" {
		return &[2]string{"NIP", formatNIP(*p.NIP)}
	}
	if n := strings.TrimSpace(p.NIKKI); n != "" {
		return &[2]string{"NIKKI", n}
	}
	return nil
}

// formatNIP: 198706142010012015 -> 19870614 201001 2 015.
func formatNIP(n string) string {
	if len(n) != 18 {
		return n
	}
	return n[:8] + " " + n[8:14] + " " + n[14:15] + " " + n[15:]
}

func gabung(sep string, bagian ...string) string {
	var isi []string
	for _, b := range bagian {
		if b = strings.TrimSpace(b); b != "" {
			isi = append(isi, b)
		}
	}
	if len(isi) == 0 {
		return "-"
	}
	return strings.Join(isi, sep)
}

func namaBerkas(s entities.Surat) string {
	nomor := strings.NewReplacer("/", "-", " ", "_").Replace(s.Nomor)
	return templates[s.Jenis].Berkas + "_" + nomor + ".pdf"
}

// isiSurat adalah teks surat yang sama untuk PDF dan Word.
type isiSurat struct {
	Kop, Judul, Nomor, Perihal, Pembuka string
	Baris                               [][2]string
	Keterangan, Penutup                 string
	Tanggal, PenandaTangan, NamaPejabat string
}

// susunIsi mengisi template jenis surat. Surat wajib sudah memuat Pendidik dan Sekolah.Sudin.
func susunIsi(s entities.Surat) isiSurat {
	t := templates[s.Jenis]
	var sudin *entities.Sudin
	unitKerja := "-"
	if s.Sekolah != nil {
		sudin = s.Sekolah.Sudin
		unitKerja = s.Sekolah.Nama
	}
	p := s.Pendidik
	ttd := penandaTangan(sudin)
	isi := strings.NewReplacer(
		"{penanda_tangan}", ttd,
		"{nama}", p.Nama,
		"{unit_kerja}", unitKerja,
		"{perihal}", s.Perihal,
	)
	baris := [][2]string{{"Nama", p.Nama}}
	if id := barisIdentitas(p); id != nil {
		baris = append(baris, *id)
	}
	baris = append(baris,
		[2]string{"Pangkat/golongan", gabung(" · ", p.Pangkat, p.Golongan)},
		[2]string{"Jabatan", gabung(" · ", p.Jabatan, p.JabatanDapodik)},
		[2]string{"Unit kerja", unitKerja},
	)
	return isiSurat{
		Kop: strings.ToUpper(kop(sudin)), Judul: t.Judul, Nomor: s.Nomor, Perihal: s.Perihal,
		Pembuka: isi.Replace(t.Pembuka), Baris: baris,
		Keterangan: strings.TrimSpace(s.Keterangan), Penutup: isi.Replace(t.Penutup),
		Tanggal: "Jakarta, " + tanggalIndonesia(s.TanggalSurat), PenandaTangan: ttd,
		NamaPejabat: "(nama & NIP pejabat penanda tangan)",
	}
}

// renderPDF membuat PDF surat dari template jenisnya.
func renderPDF(s entities.Surat) ([]byte, error) {
	i := susunIsi(s)
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetTitle(templates[s.Jenis].Label+" "+s.Nomor, true)
	pdf.SetMargins(25, 20, 25)
	pdf.SetAutoPageBreak(true, 20)
	pdf.AddPage()
	tr := pdf.UnicodeTranslatorFromDescriptor("") // UTF-8 -> cp1252 untuk font inti
	lebar, _ := pdf.GetPageSize()
	lebar -= 50

	// Kop surat (S3)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(lebar, 6, "PEMERINTAH PROVINSI DKI JAKARTA", "", 1, "C", false, 0, "")
	pdf.CellFormat(lebar, 6, "DINAS PENDIDIKAN", "", 1, "C", false, 0, "")
	pdf.SetFont("Helvetica", "B", 11)
	pdf.MultiCell(lebar, 6, tr(i.Kop), "", "C", false)
	y := pdf.GetY() + 2
	pdf.SetLineWidth(0.6)
	pdf.Line(25, y, 25+lebar, y)
	pdf.SetY(y + 8)

	pdf.SetFont("Helvetica", "BU", 12)
	pdf.CellFormat(lebar, 6, tr(i.Judul), "", 1, "C", false, 0, "")
	pdf.SetFont("Helvetica", "", 11)
	pdf.CellFormat(lebar, 6, tr("Nomor: "+i.Nomor), "", 1, "C", false, 0, "")
	pdf.Ln(4)
	pdf.MultiCell(lebar, 6, tr("Perihal: "+i.Perihal), "", "L", false)
	pdf.Ln(2)
	pdf.MultiCell(lebar, 6, tr(i.Pembuka), "", "J", false)
	pdf.Ln(2)

	for _, b := range i.Baris {
		pdf.SetX(35)
		pdf.CellFormat(40, 6, tr(b[0]), "", 0, "L", false, 0, "")
		pdf.CellFormat(4, 6, ":", "", 0, "L", false, 0, "")
		pdf.MultiCell(lebar-54, 6, tr(b[1]), "", "L", false)
	}
	pdf.Ln(3)
	if i.Keterangan != "" {
		pdf.MultiCell(lebar, 6, tr(i.Keterangan), "", "J", false)
		pdf.Ln(2)
	}
	pdf.MultiCell(lebar, 6, tr(i.Penutup), "", "J", false)

	// Blok tanda tangan basah, kanan bawah
	pdf.Ln(10)
	kolom := 25 + lebar/2
	pdf.SetX(kolom)
	pdf.MultiCell(lebar/2, 6, tr(i.Tanggal), "", "L", false)
	pdf.SetX(kolom)
	pdf.MultiCell(lebar/2, 6, tr(i.PenandaTangan+","), "", "L", false)
	pdf.Ln(22)
	pdf.SetX(kolom)
	pdf.MultiCell(lebar/2, 6, tr(i.NamaPejabat), "", "L", false)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
