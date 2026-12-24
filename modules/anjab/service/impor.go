package service

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/modules/anjab/dto"
	"github.com/Caknoooo/go-gin-clean-starter/modules/anjab/hitung"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/aktivitas"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/impor"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

const (
	lembarSekolah = "Sekolah"
	lembarRombel  = "Rombel"
	lembarGuru    = "Guru"
)

var (
	kolomSekolah = []string{"NPSN", "Nama Sekolah", "Jenjang", "Kecamatan"}
	kolomRombel  = []string{"NPSN", "Tingkat", "Jumlah Rombel", "Jumlah Siswa"}
	kolomGuru    = []string{"NPSN", "NIP", "NIK", "Nama", "Status Kepegawaian", "Golongan", "Tanggal Lahir", "TMT CPNS", "Mapel SK", "Mapel Riil", "JP Riil"}
	// Kolom identitas diformat teks di templat supaya nol di depan dan 18 digit NIP tidak rusak.
	kolomTeks = map[string]bool{"NPSN": true, "NIP": true, "NIK": true}

	polaAngka = regexp.MustCompile(`^\d+$`)
	polaNPSN  = regexp.MustCompile(`^\d{8}$`)
	romawi    = map[string]int{"I": 1, "II": 2, "III": 3, "IV": 4, "V": 5, "VI": 6, "VII": 7, "VIII": 8, "IX": 9, "X": 10, "XI": 11, "XII": 12}
)

func (s *anjabService) Templat(ctx context.Context, actor entities.User, id string) ([]byte, string, error) {
	p, err := s.repo.GetPeriode(ctx, nil, actor, id, false)
	if err != nil {
		return nil, "", err
	}
	f := excelize.NewFile()
	defer f.Close()
	teks, err := f.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return nil, "", err
	}
	tebal, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return nil, "", err
	}
	lembar := []struct {
		nama  string
		kolom []string
	}{{lembarSekolah, kolomSekolah}, {lembarRombel, kolomRombel}, {lembarGuru, kolomGuru}}
	for i, l := range lembar {
		if i == 0 {
			if err := f.SetSheetName("Sheet1", l.nama); err != nil {
				return nil, "", err
			}
		} else if _, err := f.NewSheet(l.nama); err != nil {
			return nil, "", err
		}
		if err := f.SetSheetRow(l.nama, "A1", &l.kolom); err != nil {
			return nil, "", err
		}
		for j, k := range l.kolom {
			col, _ := excelize.ColumnNumberToName(j + 1)
			_ = f.SetColWidth(l.nama, col, col, 20)
			if kolomTeks[k] {
				if err := f.SetColStyle(l.nama, col, teks); err != nil {
					return nil, "", err
				}
			}
		}
		_ = f.SetCellStyle(l.nama, "A1", fmt.Sprintf("%s1", mustCol(len(l.kolom))), tebal)
	}

	petunjuk := [][]any{
		{"Petunjuk impor data master Anjab " + p.TahunAjaran},
		{"Jenjang periode: " + strings.ReplaceAll(p.Jenjang, ",", ", ")},
		{"Sekolah: NPSN 8 digit yang terdaftar di Sudin; Jenjang harus sama dengan data sekolah."},
		{"Rombel: Tingkat 1–6 (SD), 7–9 (SMP), 10–12 (SMA/SMK), boleh angka romawi. Satu baris per tingkat."},
		{"Guru: NIP 18 digit (wajib untuk PNS/PPPK), NIK 16 digit, Status PNS / PPPK / PPPK_PW / KKI."},
		{"Tanggal ditulis YYYY-MM-DD atau sel bertipe tanggal. Guru kelas SD: isi Mapel SK \"" + hitung.MapelGuruKelas + "\"."},
		{"Data rombel dan guru sekolah yang ada di berkas menggantikan data sebelumnya untuk periode ini."},
	}
	if _, err := f.NewSheet("Petunjuk"); err != nil {
		return nil, "", err
	}
	for i, row := range petunjuk {
		if err := f.SetSheetRow("Petunjuk", fmt.Sprintf("A%d", i+1), &row); err != nil {
			return nil, "", err
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}
	return buf.Bytes(), "templat_anjab_" + strings.ReplaceAll(p.TahunAjaran, "/", "-") + ".xlsx", nil
}

func mustCol(n int) string {
	c, _ := excelize.ColumnNumberToName(n)
	return c
}

func angka(s string, minV, maxV int) (int, bool) {
	if s == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f != float64(int(f)) || int(f) < minV || int(f) > maxV {
		return 0, false
	}
	return int(f), true
}

type guruImpor struct {
	sekolah   entities.Sekolah
	nip       string
	nik       string
	nama      string
	status    string
	golongan  string
	lahir     *time.Time
	tmtCPNS   *time.Time
	mapelSK   string
	mapelRiil string
	jpRiil    int
}

type rombelImpor struct {
	sekolahID uuid.UUID
	row       entities.AnjabRombel
}

func (s *anjabService) Impor(ctx context.Context, actor entities.User, id string, req dto.ImporRequest) (dto.ImporResponse, error) {
	res := dto.ImporResponse{NamaBerkas: impor.NamaBerkas(req.Berkas), Galat: []dto.GalatImpor{}}
	p, err := s.repo.GetPeriode(ctx, nil, actor, id, false)
	if err != nil {
		return res, err
	}
	if p.DibukaAt != nil {
		return res, utils.ErrConflict("impor hanya bisa sebelum masa pembaruan dibuka")
	}

	f, err := impor.Buka(req.Berkas)
	if err != nil {
		return res, err
	}
	defer f.Close()

	lSekolah, err := impor.BacaLembar(f, lembarSekolah, kolomSekolah)
	if err != nil {
		return res, err
	}
	lRombel, err := impor.BacaLembar(f, lembarRombel, kolomRombel)
	if err != nil {
		return res, err
	}
	lGuru, err := impor.BacaLembar(f, lembarGuru, kolomGuru)
	if err != nil {
		return res, err
	}
	res.TotalBaris = len(lSekolah.Baris) + len(lRombel.Baris) + len(lGuru.Baris)
	if res.TotalBaris > impor.MaksBaris {
		return res, utils.ErrBadRequest(fmt.Sprintf("maksimal %d baris per impor", impor.MaksBaris))
	}

	semua, err := s.repo.SekolahSudin(ctx, nil, p.SudinID, urutanJenjang)
	if err != nil {
		return res, err
	}
	sekolahNPSN := map[string]entities.Sekolah{}
	sekolahID := map[uuid.UUID]bool{}
	for _, sk := range semua {
		sekolahNPSN[sk.NPSN] = sk
		sekolahID[sk.ID] = true
	}

	pm := impor.PemeriksaBaru()
	// cekNPSN memvalidasi kolom NPSN dan mengembalikan sekolahnya.
	cekNPSN := func(lembar string, baris int, npsn string) (entities.Sekolah, bool) {
		sk, ok := sekolahNPSN[npsn]
		switch {
		case !polaNPSN.MatchString(npsn):
			pm.Tambah(lembar, baris, "NPSN", npsn, "NPSN harus 8 digit")
		case !ok:
			pm.Tambah(lembar, baris, "NPSN", npsn, "NPSN tidak terdaftar di Sudin ini")
		case !dalamJenjang(p, sk.Jenjang):
			pm.Tambah(lembar, baris, "NPSN", npsn, "jenjang "+sk.Jenjang+" tidak termasuk periode ini")
		default:
			return sk, true
		}
		return sk, false
	}

	peserta := map[uuid.UUID]bool{}
	seenNPSN := map[string]bool{}
	for i, row := range lSekolah.Baris {
		b := lSekolah.Nomor[i]
		npsn := lSekolah.Sel(row, "NPSN")
		sk, ok := cekNPSN(lembarSekolah, b, npsn)
		if ok && seenNPSN[npsn] {
			pm.Tambah(lembarSekolah, b, "NPSN", npsn, "NPSN ganda di lembar Sekolah")
		}
		if j := strings.ToUpper(lSekolah.Sel(row, "Jenjang")); ok && j != "" && j != sk.Jenjang {
			pm.Tambah(lembarSekolah, b, "Jenjang", j, "tidak sesuai data sekolah ("+sk.Jenjang+")")
		}
		seenNPSN[npsn] = true
		if pm.Valid(lembarSekolah, b) {
			peserta[sk.ID] = true
		}
	}

	var rombel []rombelImpor
	seenTingkat := map[string]bool{}
	for i, row := range lRombel.Baris {
		b := lRombel.Nomor[i]
		sk, ok := cekNPSN(lembarRombel, b, lRombel.Sel(row, "NPSN"))
		tRaw := lRombel.Sel(row, "Tingkat")
		tingkat, okT := angka(tRaw, 1, 12)
		if !okT {
			tingkat, okT = romawi[strings.ToUpper(tRaw)]
		}
		if r := rentangTingkat[sk.Jenjang]; ok && (!okT || tingkat < r[0] || tingkat > r[1]) {
			pm.Tambah(lembarRombel, b, "Tingkat", tRaw, fmt.Sprintf("tingkat %s harus %d–%d", sk.Jenjang, r[0], r[1]))
		}
		jr, okR := angka(lRombel.Sel(row, "Jumlah Rombel"), 0, 200)
		if !okR {
			pm.Tambah(lembarRombel, b, "Jumlah Rombel", lRombel.Sel(row, "Jumlah Rombel"), "harus bilangan bulat 0–200")
		}
		js, okS := angka(lRombel.Sel(row, "Jumlah Siswa"), 0, 20000)
		if !okS {
			pm.Tambah(lembarRombel, b, "Jumlah Siswa", lRombel.Sel(row, "Jumlah Siswa"), "harus bilangan bulat 0–20000")
		}
		k := fmt.Sprintf("%s|%d", sk.NPSN, tingkat)
		if ok && okT && seenTingkat[k] {
			pm.Tambah(lembarRombel, b, "Tingkat", tRaw, "tingkat ganda untuk sekolah ini")
		}
		seenTingkat[k] = true
		if pm.Valid(lembarRombel, b) {
			rombel = append(rombel, rombelImpor{sk.ID, entities.AnjabRombel{Tingkat: tingkat, JumlahRombel: jr, JumlahSiswa: js}})
		}
	}

	var nips []string
	for _, row := range lGuru.Baris {
		if nip := strings.Join(strings.Fields(lGuru.Sel(row, "NIP")), ""); nip != "" {
			nips = append(nips, nip)
		}
	}
	terdaftar, err := s.repo.PendidikByNIP(ctx, nil, nips)
	if err != nil {
		return res, err
	}
	nipLain := map[string]bool{}
	for _, x := range terdaftar {
		if !sekolahID[x.SekolahID] {
			nipLain[*x.NIP] = true
		}
	}

	var guru []guruImpor
	seenNIP := map[string]bool{}
	for i, row := range lGuru.Baris {
		b := lGuru.Nomor[i]
		sk, _ := cekNPSN(lembarGuru, b, lGuru.Sel(row, "NPSN"))
		g := guruImpor{
			sekolah: sk, nip: strings.Join(strings.Fields(lGuru.Sel(row, "NIP")), ""), nik: lGuru.Sel(row, "NIK"),
			nama: rapikan(lGuru.Sel(row, "Nama")), golongan: lGuru.Sel(row, "Golongan"),
			mapelSK: rapikan(lGuru.Sel(row, "Mapel SK")), mapelRiil: rapikan(lGuru.Sel(row, "Mapel Riil")),
		}
		stRaw := lGuru.Sel(row, "Status Kepegawaian")
		g.status = impor.StatusKepegawaian(stRaw)
		if g.status == "" {
			pm.Tambah(lembarGuru, b, "Status Kepegawaian", stRaw, "harus PNS, PPPK, PPPK_PW, atau KKI")
		}
		switch {
		case g.nip == "" && (g.status == entities.StatusKepegawaianPNS || g.status == entities.StatusKepegawaianPPPK):
			pm.Tambah(lembarGuru, b, "NIP", "(kosong)", "NIP wajib untuk PNS dan PPPK")
		case g.nip != "" && (len(g.nip) != 18 || !polaAngka.MatchString(g.nip)):
			pm.Tambah(lembarGuru, b, "NIP", lGuru.Sel(row, "NIP"), "NIP harus 18 digit")
		case g.nip != "" && seenNIP[g.nip]:
			pm.Tambah(lembarGuru, b, "NIP", lGuru.Sel(row, "NIP"), "NIP ganda di lembar Guru")
		case nipLain[g.nip]:
			pm.Tambah(lembarGuru, b, "NIP", lGuru.Sel(row, "NIP"), "NIP terdaftar di sekolah di luar Sudin ini")
		}
		if g.nip != "" {
			seenNIP[g.nip] = true
		}
		switch {
		case g.nik == "":
			pm.Tambah(lembarGuru, b, "NIK", "(kosong)", "NIK wajib diisi")
		case len(g.nik) != 16 || !polaAngka.MatchString(g.nik):
			pm.Tambah(lembarGuru, b, "NIK", g.nik, "NIK harus 16 digit")
		}
		if g.nama == "" || len([]rune(g.nama)) > 150 {
			pm.Tambah(lembarGuru, b, "Nama", g.nama, "nama wajib diisi, maksimal 150 karakter")
		}
		if len(g.golongan) > 10 {
			pm.Tambah(lembarGuru, b, "Golongan", g.golongan, "maksimal 10 karakter")
		}
		var ok bool
		if g.lahir, ok = impor.Tanggal(lGuru.Sel(row, "Tanggal Lahir")); !ok {
			pm.Tambah(lembarGuru, b, "Tanggal Lahir", lGuru.Sel(row, "Tanggal Lahir"), "format tanggal harus YYYY-MM-DD")
		}
		if g.tmtCPNS, ok = impor.Tanggal(lGuru.Sel(row, "TMT CPNS")); !ok {
			pm.Tambah(lembarGuru, b, "TMT CPNS", lGuru.Sel(row, "TMT CPNS"), "format tanggal harus YYYY-MM-DD")
		}
		if g.mapelSK == "" || len([]rune(g.mapelSK)) > 100 {
			pm.Tambah(lembarGuru, b, "Mapel SK", g.mapelSK, "mapel SK wajib diisi, maksimal 100 karakter")
		}
		if len([]rune(g.mapelRiil)) > 100 {
			pm.Tambah(lembarGuru, b, "Mapel Riil", g.mapelRiil, "maksimal 100 karakter")
		}
		if v := lGuru.Sel(row, "JP Riil"); v != "" {
			if g.jpRiil, ok = angka(v, 0, 60); !ok {
				pm.Tambah(lembarGuru, b, "JP Riil", v, "harus bilangan bulat 0–60")
			}
		}
		if pm.Valid(lembarGuru, b) {
			guru = append(guru, g)
		}
	}

	res.Galat = pm.Galat
	res.BarisBermasalah = pm.JumlahSalah()
	res.BarisValid = res.TotalBaris - res.BarisBermasalah
	res.PerLembar = map[string]int{
		lembarSekolah: len(lSekolah.Baris) - hitungSalah(pm, lembarSekolah, lSekolah.Nomor),
		lembarRombel:  len(rombel),
		lembarGuru:    len(guru),
	}
	if !req.Simpan {
		return res, nil
	}
	if res.BarisValid == 0 {
		return res, utils.ErrBadRequest("tidak ada baris valid untuk disimpan")
	}

	err = s.transaksi(ctx, func(tx *gorm.DB) error {
		p, err := s.repo.GetPeriode(ctx, tx, actor, id, true)
		if err != nil {
			return err
		}
		if p.DibukaAt != nil {
			return utils.ErrConflict("impor hanya bisa sebelum masa pembaruan dibuka")
		}
		for _, r := range rombel {
			peserta[r.sekolahID] = true
		}
		for _, g := range guru {
			peserta[g.sekolah.ID] = true
		}
		anjab := map[uuid.UUID]entities.AnjabSekolah{}
		for sid := range peserta {
			a, _, err := s.pastikanPeserta(ctx, tx, actor, p.ID, sid)
			if err != nil {
				return err
			}
			anjab[sid] = a
		}

		rombelPer := map[uuid.UUID][]entities.AnjabRombel{}
		for _, r := range rombel {
			rombelPer[r.sekolahID] = append(rombelPer[r.sekolahID], r.row)
		}
		for sid, rows := range rombelPer {
			if err := s.repo.ReplaceRombel(ctx, tx, anjab[sid], rows); err != nil {
				return err
			}
		}

		guruPer, err := s.upsertPendidik(ctx, tx, guru)
		if err != nil {
			return err
		}
		for sid, rows := range guruPer {
			if err := s.repo.ReplaceGuru(ctx, tx, anjab[sid], rows); err != nil {
				return err
			}
		}
		return aktivitas.Catat(tx, actor.ID, "anjab.impor", "anjab_periode", p.ID,
			fmt.Sprintf("%s · %d baris valid dari %d", res.NamaBerkas, res.BarisValid, res.TotalBaris))
	})
	if err != nil {
		return res, err
	}
	res.Tersimpan = true
	return res, nil
}

func hitungSalah(pm *impor.Pemeriksa, lembar string, nomor []int) int {
	n := 0
	for _, b := range nomor {
		if !pm.Valid(lembar, b) {
			n++
		}
	}
	return n
}

// upsertPendidik menyimpan guru hasil impor ke tabel pendidik: cocok berdasar NIP, atau
// (tanpa NIP) berdasar nama di sekolah yang sama. Mengembalikan baris anjab_guru per sekolah.
func (s *anjabService) upsertPendidik(ctx context.Context, tx *gorm.DB, guru []guruImpor) (map[uuid.UUID][]entities.AnjabGuru, error) {
	var nips []string
	var sekolahTanpaNIP []uuid.UUID
	for _, g := range guru {
		if g.nip != "" {
			nips = append(nips, g.nip)
		} else {
			sekolahTanpaNIP = append(sekolahTanpaNIP, g.sekolah.ID)
		}
	}
	adaNIP, err := s.repo.PendidikByNIP(ctx, tx, nips)
	if err != nil {
		return nil, err
	}
	byNIP := map[string]entities.Pendidik{}
	for _, x := range adaNIP {
		byNIP[*x.NIP] = x
	}
	tanpaNIP, err := s.repo.PendidikTanpaNIP(ctx, tx, sekolahTanpaNIP)
	if err != nil {
		return nil, err
	}
	byNama := map[string]entities.Pendidik{}
	for _, x := range tanpaNIP {
		byNama[x.SekolahID.String()+"|"+strings.ToLower(x.Nama)] = x
	}

	out := map[uuid.UUID][]entities.AnjabGuru{}
	seen := map[uuid.UUID]map[uuid.UUID]bool{}
	for _, g := range guru {
		var pd entities.Pendidik
		var ada bool
		if g.nip != "" {
			pd, ada = byNIP[g.nip]
		} else {
			pd, ada = byNama[g.sekolah.ID.String()+"|"+strings.ToLower(g.nama)]
		}
		if !ada {
			pd = entities.Pendidik{Jabatan: "Guru Mapel"}
			if hitung.KunciMapel(g.mapelSK) == hitung.KunciMapel(hitung.MapelGuruKelas) {
				pd.Jabatan = hitung.MapelGuruKelas
			}
		}
		pd.Sekolah = nil
		pd.SekolahID, pd.Nama, pd.NIK, pd.StatusKepegawaian = g.sekolah.ID, g.nama, entities.NIK(g.nik), g.status
		if g.nip != "" {
			nip := g.nip
			pd.NIP = &nip
		}
		if g.golongan != "" {
			pd.Golongan = g.golongan
		}
		if g.lahir != nil {
			pd.TanggalLahir = g.lahir
		}
		if g.tmtCPNS != nil {
			pd.TMTCPNS = g.tmtCPNS
		}
		if err := s.repo.SavePendidik(ctx, tx, &pd); err != nil {
			if utils.Duplikat(err) {
				return nil, utils.ErrConflict("NIP " + g.nip + " sudah terdaftar")
			}
			return nil, err
		}
		if g.nip == "" {
			byNama[g.sekolah.ID.String()+"|"+strings.ToLower(g.nama)] = pd
		}
		if seen[g.sekolah.ID] == nil {
			seen[g.sekolah.ID] = map[uuid.UUID]bool{}
		}
		if seen[g.sekolah.ID][pd.ID] {
			continue // nama sama tanpa NIP di sekolah yang sama: dihitung sekali
		}
		seen[g.sekolah.ID][pd.ID] = true
		out[g.sekolah.ID] = append(out[g.sekolah.ID], entities.AnjabGuru{
			PendidikID: pd.ID, MapelSK: g.mapelSK, MapelRiil: g.mapelRiil, JPRiil: g.jpRiil,
		})
	}
	return out, nil
}
