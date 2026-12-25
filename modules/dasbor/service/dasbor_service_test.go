package service

import (
	"context"
	"testing"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/modules/dasbor/repository"
	"github.com/Caknoooo/go-gin-clean-starter/modules/dasbor/spek"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/constants"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/helpers"
)

type repoSatuSurat struct {
	repository.DasborRepository
	diperbarui time.Time
}

func (r repoSatuSurat) Baris(context.Context, entities.User, spek.Modul, repository.Saring) ([]repository.Baris, int64, error) {
	return []repository.Baris{{Status: "menunggu_ttd", UpdatedAt: r.diperbarui}}, 1, nil
}

// Server berjalan di UTC; pukul 00.00-06.59 WIB tanggalnya tertinggal satu hari.
func TestTenggatTugasMemakaiTanggalWIB(t *testing.T) {
	dini := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC) // Selasa 8 Des 01.00 WIB
	s := &dasborService{repo: repoSatuSurat{diperbarui: dini}, now: func() time.Time { return dini.In(helpers.WIB) }}
	res, err := s.Tugas(context.Background(), entities.User{Role: constants.ENUM_ROLE_STAF_SUDIN}, "", "surat", "", 0, 10)
	if err != nil || len(res.Items) != 1 {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	// Surat bertenggat 3 hari kerja: Rabu, Kamis, Jumat.
	if it := res.Items[0]; it.Tenggat != "2026-12-11" || it.SisaHari != 3 {
		t.Errorf("tenggat %s, sisa %d hari; mau 2026-12-11, 3 hari", it.Tenggat, it.SisaHari)
	}
	if loc := NewDasborService(nil).(*dasborService).now().Location(); loc != helpers.WIB {
		t.Errorf("jam dasbor memakai %s, mau WIB", loc)
	}
}

type repoUrutan struct {
	repository.DasborRepository
	baris []repository.Baris
}

func (r repoUrutan) Baris(context.Context, entities.User, spek.Modul, repository.Saring) ([]repository.Baris, int64, error) {
	return r.baris, int64(len(r.baris)), nil
}

func TestUrutanTugas(t *testing.T) {
	hari := func(d int) time.Time { return time.Date(2026, 12, d, 3, 0, 0, 0, time.UTC) }
	// Tenggat dihitung dari UpdatedAt, jadi urutannya sengaja dibuat berbeda dari CreatedAt.
	s := &dasborService{now: func() time.Time { return hari(26) }, repo: repoUrutan{baris: []repository.Baris{
		{Nomor: "tengah", Status: "menunggu_ttd", CreatedAt: hari(8), UpdatedAt: hari(8)},
		{Nomor: "lama", Status: "menunggu_ttd", CreatedAt: hari(1), UpdatedAt: hari(22)},
		{Nomor: "baru", Status: "menunggu_ttd", CreatedAt: hari(15), UpdatedAt: hari(15)},
	}}}
	for urut, mau := range map[string][]string{
		"":          {"baru", "tengah", "lama"},
		UrutTenggat: {"tengah", "baru", "lama"},
	} {
		res, err := s.Tugas(context.Background(), entities.User{Role: constants.ENUM_ROLE_STAF_SUDIN}, "", "surat", urut, 0, 10)
		if err != nil || len(res.Items) != len(mau) {
			t.Fatalf("urut %q: res = %+v, err = %v", urut, res, err)
		}
		for i, it := range res.Items {
			if it.Nomor != mau[i] {
				t.Errorf("urut %q posisi %d = %s, mau %s", urut, i, it.Nomor, mau[i])
			}
		}
	}
}
