package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/modules/kenaikanpangkat/dto"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/aktivitas"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/helpers"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (s *kpService) Pengaturan(ctx context.Context) (entities.KenaikanPangkatPengaturan, error) {
	p, err := s.repo.Pengaturan(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entities.KenaikanPangkatPengaturan{TahunDiGolongan: entities.KPTahunBawaan, Persyaratan: entities.KPSyaratBawaan}, nil
	}
	return p, err
}

func (s *kpService) UbahPengaturan(ctx context.Context, actor entities.User, req dto.PengaturanRequest) (entities.KenaikanPangkatPengaturan, error) {
	lama, err := s.Pengaturan(ctx)
	if err != nil {
		return lama, err
	}
	syarat, err := susunSyarat(req.Persyaratan, lama.Persyaratan)
	if err != nil {
		return lama, err
	}
	p := entities.KenaikanPangkatPengaturan{TahunDiGolongan: req.TahunDiGolongan, Persyaratan: syarat, DiubahOleh: actor.ID}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.SavePengaturan(ctx, tx, &p); err != nil {
			return err
		}
		return aktivitas.Catat(tx, actor.ID, "kenaikan_pangkat.pengaturan", "kenaikan_pangkat", uuid.Nil,
			fmt.Sprintf("minimal %d tahun di golongan, %d persyaratan", p.TahunDiGolongan, len(syarat)))
	})
	return p, err
}

// susunSyarat memeriksa persyaratan dan memberi kode pada yang baru; kode lama dipertahankan.
func susunSyarat(req []dto.SyaratRequest, lama []entities.KPSyarat) ([]entities.KPSyarat, error) {
	kodeLama := map[string]bool{}
	for _, s := range lama {
		kodeLama[s.Kode] = true
	}
	kode, label := map[string]bool{}, map[string]bool{}
	for _, r := range req {
		if kodeLama[r.Kode] {
			if kode[r.Kode] {
				return nil, utils.ErrBadRequest("persyaratan " + r.Label + " dikirim dua kali")
			}
			kode[r.Kode] = true
		}
	}
	out := make([]entities.KPSyarat, 0, len(req))
	adaBerkas := false
	for _, r := range req {
		nama := strings.TrimSpace(r.Label)
		if nama == "" {
			return nil, utils.ErrBadRequest("nama persyaratan wajib diisi")
		}
		if label[strings.ToLower(nama)] {
			return nil, utils.ErrBadRequest("nama persyaratan " + nama + " dipakai dua kali")
		}
		label[strings.ToLower(nama)] = true
		if !kodeLama[r.Kode] {
			r.Kode = helpers.KodeDari(nama, 40, func(k string) bool { return kode[k] })
			kode[r.Kode] = true
		}
		adaBerkas = adaBerkas || (r.Tipe == entities.KPTipeBerkas && r.Wajib)
		out = append(out, entities.KPSyarat{Kode: r.Kode, Label: nama, Tipe: r.Tipe, Wajib: r.Wajib})
	}
	if !adaBerkas {
		return nil, utils.ErrBadRequest("minimal satu persyaratan harus berupa berkas wajib")
	}
	return out, nil
}

var polaAngka = regexp.MustCompile(`^\d+([.,]\d+)?$`)

// cekIsian memeriksa persyaratan selain berkas dan membuang nilai kosong.
func cekIsian(isian map[string]string, syarat []entities.KPSyarat) (map[string]string, error) {
	out := map[string]string{}
	kenal := map[string]bool{}
	for _, s := range syarat {
		if s.Tipe == entities.KPTipeBerkas {
			continue
		}
		kenal[s.Kode] = true
		v := strings.TrimSpace(isian[s.Kode])
		if v == "" {
			if s.Wajib {
				return nil, utils.ErrBadRequest(s.Label + " wajib diisi")
			}
			continue
		}
		switch s.Tipe {
		case entities.KPTipeAngka:
			if !polaAngka.MatchString(v) {
				return nil, utils.ErrBadRequest(s.Label + " harus berupa angka")
			}
		case entities.KPTipeTanggal:
			if _, err := time.Parse(tglFormat, v); err != nil {
				return nil, utils.ErrBadRequest(s.Label + " harus berupa tanggal")
			}
		}
		out[s.Kode] = v
	}
	for k := range isian {
		if !kenal[k] {
			return nil, utils.ErrBadRequest("isian tidak dikenal: " + k)
		}
	}
	return out, nil
}
