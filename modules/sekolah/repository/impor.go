package repository

import (
	"context"
	"slices"
	"strings"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/aktivitas"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/impor"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/wilayah"
	"gorm.io/gorm"
)

const lembarSekolah = "Sekolah"

var (
	kolomSekolah = []string{"NPSN", "Nama", "Jenjang", "Kecamatan", "Alamat"}
	jenjang      = []string{"PAUD", "SD", "SMP", "SMA", "SMK", "SLB"}
)

type ImporData struct {
	impor.Request
	SudinID string `form:"sudin_id" binding:"omitempty,uuid"`
}

func (r *sekolahRepository) sudinImpor(ctx context.Context, actor entities.User, pilihan string) (entities.Sudin, error) {
	var s entities.Sudin
	id, err := sudinTujuan(r.db.WithContext(ctx), actor, pilihan)
	if err != nil {
		return s, err
	}
	err = r.db.WithContext(ctx).Take(&s, "id = ?", id).Error
	return s, err
}

func (r *sekolahRepository) Templat(ctx context.Context, actor entities.User, sudinID string) ([]byte, error) {
	sudin, err := r.sudinImpor(ctx, actor, sudinID)
	if err != nil {
		return nil, err
	}
	return impor.Templat(lembarSekolah, kolomSekolah,
		map[string][]string{"Jenjang": jenjang, "Kecamatan": wilayah.Kecamatan[sudin.Kode]},
		[]string{
			"Petunjuk impor sekolah Sudin " + sudin.Nama,
			"Satu baris untuk satu sekolah. NPSN, Nama, dan Jenjang wajib diisi.",
			"NPSN 8 digit dan belum terdaftar. Sekolah yang sudah ada diubah lewat halaman Kelola sekolah.",
			"Jenjang: " + strings.Join(jenjang, ", ") + ".",
			"Kecamatan: " + strings.Join(wilayah.Kecamatan[sudin.Kode], ", ") + ".",
		})
}

// Impor hanya menambah sekolah baru. Tanpa Simpan, hasilnya sekadar pemeriksaan.
func (r *sekolahRepository) Impor(ctx context.Context, actor entities.User, d ImporData) (impor.Response, error) {
	var res impor.Response
	sudin, err := r.sudinImpor(ctx, actor, d.SudinID)
	if err != nil {
		return res, err
	}
	f, err := impor.Buka(d.Berkas)
	if err != nil {
		return res, err
	}
	defer f.Close()
	l, err := impor.BacaLembar(f, lembarSekolah, kolomSekolah)
	if err != nil {
		return res, err
	}

	npsn := make([]string, len(l.Baris))
	for i, row := range l.Baris {
		npsn[i] = l.Sel(row, "NPSN")
	}
	var terdaftar []string
	if err := r.db.WithContext(ctx).Model(&entities.Sekolah{}).Where("npsn IN ?", npsn).Pluck("npsn", &terdaftar).Error; err != nil {
		return res, err
	}
	dipakai := map[string]string{}
	for _, n := range terdaftar {
		dipakai[n] = "NPSN sudah terdaftar"
	}

	kecamatan := wilayah.Kecamatan[sudin.Kode]
	pm := impor.PemeriksaBaru()
	var baru []entities.Sekolah
	for i, row := range l.Baris {
		b := l.Nomor[i]
		isi := l.Isian(i, kolomSekolah)
		if j := isi["jenjang"]; j != "" {
			isi["jenjang"] = strings.ToUpper(j)
		}
		if k := isi["kecamatan"]; k != "" && len(kecamatan) > 0 {
			n := slices.IndexFunc(kecamatan, func(x string) bool { return strings.EqualFold(x, k) })
			if n < 0 {
				pm.Tambah(lembarSekolah, b, "Kecamatan", k, "bukan kecamatan di "+sudin.Nama)
			} else {
				isi["kecamatan"] = kecamatan[n]
			}
		}
		var t TambahData
		if err := pm.Periksa(l, i, kolomSekolah, isi, &t); err != nil {
			return res, err
		}
		if m := dipakai[t.NPSN]; m != "" {
			pm.Tambah(lembarSekolah, b, "NPSN", l.Sel(row, "NPSN"), m)
		}
		if t.NPSN != "" {
			dipakai[t.NPSN] = "NPSN ganda di berkas ini"
		}
		if pm.Valid(lembarSekolah, b) {
			baru = append(baru, entities.Sekolah{
				SudinID: sudin.ID, NPSN: t.NPSN, Nama: t.Nama, Jenjang: t.Jenjang, Kecamatan: t.Kecamatan, Alamat: t.Alamat,
			})
		}
	}

	res = pm.Hasil(d.Berkas, l)
	if !d.Simpan {
		return res, nil
	}
	if len(baru) == 0 {
		return res, utils.ErrBadRequest("tidak ada baris valid untuk disimpan")
	}
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.CreateInBatches(&baru, 500).Error; err != nil {
			return galatSimpan(err)
		}
		for _, s := range baru {
			if err := aktivitas.Catat(tx, actor.ID, "sekolah.tambah", "sekolah", s.ID, s.NPSN+" "+s.Nama); err != nil {
				return err
			}
		}
		return nil
	})
	res.Tersimpan = err == nil
	return res, err
}
