package service

import (
	"context"
	"errors"
	"strings"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/modules/surat/dto"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/aktivitas"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/helpers"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func jenisRespons(j entities.SuratJenis) dto.JenisResponse {
	return dto.JenisResponse{
		Kode: j.Kode, Label: j.Label, Deskripsi: j.Deskripsi, Judul: j.Judul,
		Pembuka: j.Pembuka, Penutup: j.Penutup, BanyakGuru: j.BanyakGuru, Aktif: j.Aktif,
	}
}

func (s *suratService) Jenis(ctx context.Context) ([]dto.JenisResponse, error) {
	khusus, err := s.repo.Jenis(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.JenisResponse, 0, len(urutanJenis)+len(khusus))
	for _, k := range urutanJenis {
		t := templates[k]
		out = append(out, dto.JenisResponse{
			Kode: k, Label: t.Label, Deskripsi: t.Deskripsi, Bawaan: true,
			Judul: t.Judul, Pembuka: t.Pembuka, Penutup: t.Penutup, Aktif: true,
		})
	}
	for _, j := range khusus {
		out = append(out, jenisRespons(j))
	}
	return out, nil
}

// jenisTersedia memastikan jenis surat bisa dipakai dan memberi tahu apakah boleh banyak pendidik.
func (s *suratService) jenisTersedia(ctx context.Context, kode string) (bool, error) {
	if _, ok := templates[kode]; ok {
		return false, nil
	}
	j, err := s.repo.GetJenis(ctx, nil, kode)
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && !j.Aktif) {
		return false, utils.ErrBadRequest("jenis surat tidak tersedia")
	}
	return j.BanyakGuru, err
}

func (s *suratService) TambahJenis(ctx context.Context, actor entities.User, req dto.JenisRequest) (dto.JenisResponse, error) {
	semua, err := s.Jenis(ctx)
	if err != nil {
		return dto.JenisResponse{}, err
	}
	var j entities.SuratJenis
	if err := isiJenis(&j, req, semua); err != nil {
		return dto.JenisResponse{}, err
	}
	j.Kode = helpers.KodeDari(j.Label, 40, func(k string) bool {
		for _, x := range semua {
			if x.Kode == k {
				return true
			}
		}
		return false
	})
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.CreateJenis(ctx, tx, &j); err != nil {
			if utils.Duplikat(err) {
				return utils.ErrConflict("jenis surat " + j.Label + " sudah ada")
			}
			return err
		}
		return aktivitas.Catat(tx, actor.ID, "surat.jenis_tambah", "surat_jenis", uuid.Nil, j.Label)
	})
	return jenisRespons(j), err
}

func (s *suratService) UbahJenis(ctx context.Context, actor entities.User, kode string, req dto.JenisRequest) (dto.JenisResponse, error) {
	if _, ok := templates[kode]; ok {
		return dto.JenisResponse{}, utils.ErrBadRequest("jenis surat bawaan tidak bisa diubah")
	}
	j, err := s.repo.GetJenis(ctx, nil, kode)
	if err != nil {
		return dto.JenisResponse{}, err
	}
	semua, err := s.Jenis(ctx)
	if err != nil {
		return dto.JenisResponse{}, err
	}
	if err := isiJenis(&j, req, semua); err != nil {
		return dto.JenisResponse{}, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.UpdateJenis(ctx, tx, &j); err != nil {
			return err
		}
		return aktivitas.Catat(tx, actor.ID, "surat.jenis_ubah", "surat_jenis", uuid.Nil, j.Label)
	})
	return jenisRespons(j), err
}

// isiJenis menerapkan isian ke j; nama tidak boleh sama dengan jenis surat lain.
func isiJenis(j *entities.SuratJenis, req dto.JenisRequest, semua []dto.JenisResponse) error {
	j.Label, j.Deskripsi = strings.TrimSpace(req.Label), strings.TrimSpace(req.Deskripsi)
	j.Judul, j.Pembuka, j.Penutup = strings.TrimSpace(req.Judul), strings.TrimSpace(req.Pembuka), strings.TrimSpace(req.Penutup)
	j.BanyakGuru, j.Aktif = req.BanyakGuru, req.Aktif == nil || *req.Aktif
	if j.Label == "" || j.Judul == "" || j.Pembuka == "" || j.Penutup == "" {
		return utils.ErrBadRequest("nama, judul, pembuka, dan penutup surat wajib diisi")
	}
	for _, x := range semua {
		if x.Kode != j.Kode && strings.EqualFold(x.Label, j.Label) {
			return utils.ErrConflict("jenis surat " + j.Label + " sudah ada")
		}
	}
	return nil
}

// simpanPendidikLain menautkan pendidik kedua dan seterusnya; semuanya harus dalam scope actor.
func (s *suratService) simpanPendidikLain(ctx context.Context, tx *gorm.DB, actor entities.User, sr entities.Surat, ids []string) error {
	ada := map[uuid.UUID]bool{sr.PendidikID: true}
	for i, id := range ids {
		p, err := s.repo.GetPendidik(ctx, tx, actor, id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ErrNotFound("pendidik tidak ditemukan")
		}
		if err != nil {
			return err
		}
		if ada[p.ID] {
			return utils.ErrBadRequest(p.Nama + " dipilih lebih dari sekali")
		}
		ada[p.ID] = true
		if err := s.repo.AddPendidikLain(ctx, tx, &entities.SuratPendidik{SuratID: sr.ID, PendidikID: p.ID, Urutan: i + 2}); err != nil {
			return err
		}
	}
	return nil
}
