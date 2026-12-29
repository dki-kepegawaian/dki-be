package service

import (
	"context"
	"strings"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/modules/pendidik/dto"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/impor"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/google/uuid"
)

const (
	lembarGuru    = "Guru"
	kolomKategori = "Kategori"
)

var (
	kolomGuru = []string{
		"NPSN", "Nama", "Status Kepegawaian", "NIP", "NIK", "NUPTK", "NRK", "NIKKI", "Tanggal Lahir",
		"Golongan", "Pangkat", "TMT CPNS", "TMT Golongan", "Jabatan", "Jabatan Dapodik", "Program Studi",
		"Sertifikasi", "Email", "Telepon", "Alamat Domisili", "Kota Domisili", kolomKategori,
	}
	// Tulisan di sel dan kodenya; kosong berarti pendidik.
	kategori = map[string]string{
		"pendidik": entities.KategoriPendidik, "guru": entities.KategoriPendidik,
		"tendik": entities.KategoriTendik, "tenaga kependidikan": entities.KategoriTendik,
		"kepala sekolah": entities.KategoriKepalaSekolah,
	}
	kolomTanggal = map[string]string{"Tanggal Lahir": "tanggal_lahir", "TMT CPNS": "tmt_cpns", "TMT Golongan": "tmt_golongan"}
)

func (s *pendidikService) Templat() ([]byte, error) {
	return impor.Templat(lembarGuru, kolomGuru,
		map[string][]string{
			"Status Kepegawaian": {
				entities.StatusKepegawaianPNS, entities.StatusKepegawaianPPPK, entities.StatusKepegawaianPPPKPW, entities.StatusKepegawaianKKI,
			},
			kolomKategori: {"Pendidik", "Tendik", "Kepala Sekolah"},
		},
		[]string{
			"Petunjuk impor data guru",
			"Satu baris untuk satu guru. NPSN, Nama, dan Status Kepegawaian wajib diisi; kolom lain boleh menyusul.",
			"NPSN: 8 digit, sekolahnya harus sudah terdaftar di Kelola sekolah.",
			"Status Kepegawaian: PNS, PPPK, PPPK_PW (paruh waktu), atau KKI.",
			"Kategori: Pendidik, Tendik, atau Kepala Sekolah. Kosong berarti Pendidik.",
			"NIP 18 digit; NIK dan NUPTK 16 digit. Tanggal ditulis YYYY-MM-DD.",
			"Pangkat, TMT CPNS, dan TMT Golongan hanya untuk PNS; NIKKI hanya untuk KKI. Kosongkan yang tidak berlaku.",
			"Guru yang sudah terdaftar tidak ditimpa. Ubah datanya lewat halaman Data Pendidik.",
		})
}

func tanpaSpasi(s string) string { return strings.Join(strings.Fields(s), "") }

func kunciNama(sekolah uuid.UUID, nama string) string {
	return sekolah.String() + "|" + strings.ToLower(nama)
}

// Impor hanya menambah guru baru. Tanpa Simpan, hasilnya sekadar pemeriksaan.
func (s *pendidikService) Impor(ctx context.Context, actor entities.User, req impor.Request) (impor.Response, error) {
	var res impor.Response
	f, err := impor.Buka(req.Berkas)
	if err != nil {
		return res, err
	}
	defer f.Close()
	l, err := impor.BacaLembar(f, lembarGuru, kolomGuru, kolomKategori) // templat lama belum punya kolom Kategori
	if err != nil {
		return res, err
	}

	var npsn, nip []string
	for _, row := range l.Baris {
		npsn = append(npsn, l.Sel(row, "NPSN"))
		nip = append(nip, tanpaSpasi(l.Sel(row, "NIP")))
	}
	sekolah, err := s.repo.SekolahByNPSN(ctx, actor, npsn)
	if err != nil {
		return res, err
	}
	ada, err := s.repo.Terdaftar(ctx, nip, sekolah)
	if err != nil {
		return res, err
	}
	// Tanpa NIP, guru dikenali dari nama di sekolah yang sama supaya impor ulang tidak menggandakannya.
	nipDipakai, namaDipakai := map[string]string{}, map[string]string{}
	for _, p := range ada {
		if p.NIP != nil {
			nipDipakai[*p.NIP] = "NIP sudah terdaftar"
		} else {
			namaDipakai[kunciNama(p.SekolahID, p.Nama)] = "guru tanpa NIP dengan nama ini sudah terdaftar di sekolahnya"
		}
	}

	pm := impor.PemeriksaBaru()
	var baru []entities.Pendidik
	for i, row := range l.Baris {
		b := l.Nomor[i]
		isi := l.Isian(i, kolomGuru)
		if v := isi["status_kepegawaian"]; v != "" {
			if kode := impor.StatusKepegawaian(v); kode != "" {
				isi["status_kepegawaian"] = kode
			}
		}
		if v := isi["kategori"]; v != "" {
			if kode := kategori[strings.ToLower(strings.Join(strings.Fields(v), " "))]; kode != "" {
				isi["kategori"] = kode
			}
		}
		for _, k := range []string{"nip", "nik", "nuptk"} {
			if isi[k] != "" {
				isi[k] = tanpaSpasi(isi[k])
			}
		}
		for judul, k := range kolomTanggal {
			t, ok := impor.Tanggal(isi[k])
			if !ok {
				pm.Tambah(lembarGuru, b, judul, isi[k], "format tanggal harus YYYY-MM-DD")
			}
			delete(isi, k)
			if t != nil {
				isi[k] = t.Format("2006-01-02")
			}
		}
		sk, ok := sekolah[isi["npsn"]]
		if !ok {
			pm.Tambah(lembarGuru, b, "NPSN", isi["npsn"], "NPSN tidak terdaftar di wilayah Anda")
		}
		var r dto.PendidikRequest
		if err := pm.Periksa(l, i, kolomGuru, isi, &r); err != nil {
			return res, err
		}
		if r.NIP != nil {
			if m := nipDipakai[*r.NIP]; m != "" {
				pm.Tambah(lembarGuru, b, "NIP", l.Sel(row, "NIP"), m)
			}
			nipDipakai[*r.NIP] = "NIP ganda di berkas ini"
		} else if ok && r.Nama != "" {
			k := kunciNama(sk, r.Nama)
			if m := namaDipakai[k]; m != "" {
				pm.Tambah(lembarGuru, b, "Nama", r.Nama, m)
			}
			namaDipakai[k] = "nama ganda tanpa NIP di sekolah yang sama"
		}
		if pm.Valid(lembarGuru, b) {
			p := entities.Pendidik{SekolahID: sk}
			terapkan(&p, r)
			baru = append(baru, p)
		}
	}

	res = pm.Hasil(req.Berkas, l)
	if !req.Simpan {
		return res, nil
	}
	if len(baru) == 0 {
		return res, utils.ErrBadRequest("tidak ada baris valid untuk disimpan")
	}
	err = galatNIP(s.repo.TambahBanyak(ctx, baru))
	res.Tersimpan = err == nil
	return res, err
}
