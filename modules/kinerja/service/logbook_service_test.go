package service

import (
	"testing"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/modules/kinerja/dto"
)

func TestTerapkanLogbook(t *testing.T) {
	// 18.00 UTC tanggal 22 sudah tanggal 23 di WIB.
	kini := time.Date(2026, 12, 22, 18, 0, 0, 0, time.UTC)
	for nama, k := range map[string]struct {
		req dto.LogbookRequest
		ok  bool
	}{
		"hadir lengkap hari ini WIB": {dto.LogbookRequest{Tanggal: "2026-12-23", Kehadiran: "hadir", Uraian: "a", Capaian: "b"}, true},
		"hadir besok":                {dto.LogbookRequest{Tanggal: "2026-12-24", Kehadiran: "hadir", Uraian: "a", Capaian: "b"}, false},
		"hadir uraian spasi":         {dto.LogbookRequest{Tanggal: "2026-12-23", Kehadiran: "hadir", Uraian: "  ", Capaian: "b"}, false},
		"hadir tanpa capaian":        {dto.LogbookRequest{Tanggal: "2026-12-23", Kehadiran: "hadir", Uraian: "a"}, false},
		"libur di masa depan":        {dto.LogbookRequest{Tanggal: "2026-12-25", Kehadiran: "libur", Capaian: "b"}, true},
	} {
		var l entities.KinerjaLogbook
		if err := terapkanLogbook(&l, k.req, kini); (err == nil) != k.ok {
			t.Errorf("%s: err = %v", nama, err)
		}
		if l.Kehadiran == "libur" && l.Capaian != "" {
			t.Errorf("%s: capaian hari libur harus kosong", nama)
		}
	}
}
