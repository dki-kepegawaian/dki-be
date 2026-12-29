package service

import (
	"context"
	"strings"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/modules/dapodik/dto"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/aktivitas"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/helpers"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (s *dapodikService) Layanan(ctx context.Context) ([]entities.DapodikLayanan, error) {
	return s.repo.Layanan(ctx)
}

func (s *dapodikService) TambahLayanan(ctx context.Context, actor entities.User, req dto.LayananRequest) (entities.DapodikLayanan, error) {
	l := entities.DapodikLayanan{Urutan: 100}
	semua, err := s.repo.Layanan(ctx)
	if err != nil {
		return l, err
	}
	if err := isiLayanan(&l, req, semua); err != nil {
		return l, err
	}
	l.Kode = helpers.KodeDari(l.Label, 30, func(k string) bool {
		for _, x := range semua {
			if x.Kode == k {
				return true
			}
		}
		return false
	})
	return l, s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.CreateLayanan(ctx, tx, &l); err != nil {
			if utils.Duplikat(err) {
				return utils.ErrConflict("layanan " + l.Label + " sudah ada")
			}
			return err
		}
		return aktivitas.Catat(tx, actor.ID, "dapodik.layanan_tambah", "dapodik_layanan", uuid.Nil, l.Label)
	})
}

func (s *dapodikService) UbahLayanan(ctx context.Context, actor entities.User, kode string, req dto.LayananRequest) (entities.DapodikLayanan, error) {
	l, err := s.repo.GetLayanan(ctx, nil, kode)
	if err != nil {
		return l, err
	}
	semua, err := s.repo.Layanan(ctx)
	if err != nil {
		return l, err
	}
	if err := isiLayanan(&l, req, semua); err != nil {
		return l, err
	}
	return l, s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.repo.UpdateLayanan(ctx, tx, &l); err != nil {
			return err
		}
		return aktivitas.Catat(tx, actor.ID, "dapodik.layanan_ubah", "dapodik_layanan", uuid.Nil, l.Label)
	})
}

// isiLayanan menerapkan isian ke l; nama tidak boleh sama dengan layanan lain.
func isiLayanan(l *entities.DapodikLayanan, req dto.LayananRequest, semua []entities.DapodikLayanan) error {
	l.Label, l.Deskripsi = strings.TrimSpace(req.Label), strings.TrimSpace(req.Deskripsi)
	l.Aktif = req.Aktif == nil || *req.Aktif
	if l.Label == "" {
		return utils.ErrBadRequest("nama layanan wajib diisi")
	}
	for _, x := range semua {
		if x.Kode != l.Kode && strings.EqualFold(x.Label, l.Label) {
			return utils.ErrConflict("layanan " + l.Label + " sudah ada")
		}
	}
	return nil
}
