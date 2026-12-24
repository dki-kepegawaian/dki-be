package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	dokumenService "github.com/Caknoooo/go-gin-clean-starter/modules/dokumen/service"
	"github.com/Caknoooo/go-gin-clean-starter/modules/kinerja/dto"
	"github.com/Caknoooo/go-gin-clean-starter/modules/kinerja/repository"
	notifikasiService "github.com/Caknoooo/go-gin-clean-starter/modules/notifikasi/service"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/aktivitas"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/helpers"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LogbookService interface {
	Bulan(ctx context.Context, actor entities.User, pendidikID string, awal time.Time) (dto.LogbookBulanResponse, error)
	Rekap(ctx context.Context, actor entities.User, search string, awal time.Time, offset, limit int) ([]dto.LogbookRekapResponse, int64, error)
	Buat(ctx context.Context, actor entities.User, req dto.LogbookBuatRequest) (dto.LogbookResponse, error)
	Ubah(ctx context.Context, actor entities.User, id string, req dto.LogbookRequest) (dto.LogbookResponse, error)
	Hapus(ctx context.Context, actor entities.User, id string) error
	Ajukan(ctx context.Context, actor entities.User, req dto.LogbookAjukanRequest) (int64, error)
	Setujui(ctx context.Context, actor entities.User, id string, req dto.LogbookSetujuiRequest) (dto.LogbookResponse, error)
	Kembalikan(ctx context.Context, actor entities.User, id string, req dto.LogbookKembalikanRequest) (dto.LogbookResponse, error)
}

type logbookService struct {
	repo       repository.LogbookRepository
	kinerja    repository.KinerjaRepository
	dokumen    dokumenService.DokumenService
	notifikasi notifikasiService.NotifikasiService
	db         *gorm.DB
}

func NewLogbookService(
	repo repository.LogbookRepository,
	kinerja repository.KinerjaRepository,
	dokumen dokumenService.DokumenService,
	notifikasi notifikasiService.NotifikasiService,
	db *gorm.DB,
) LogbookService {
	return &logbookService{repo: repo, kinerja: kinerja, dokumen: dokumen, notifikasi: notifikasi, db: db}
}

// terapkanLogbook memeriksa isian lalu menyalinnya ke l. Hari hadir wajib berisi kegiatan dan
// capaian serta tidak boleh di masa depan; hari tidak aktif boleh dicatat lebih awal.
func terapkanLogbook(l *entities.KinerjaLogbook, req dto.LogbookRequest, kini time.Time) error {
	tanggal, err := time.Parse(time.DateOnly, req.Tanggal)
	if err != nil {
		return utils.ErrBadRequest("tanggal bukan tanggal yang benar")
	}
	uraian, capaian := strings.TrimSpace(req.Uraian), strings.TrimSpace(req.Capaian)
	if req.Kehadiran == entities.LogbookHadir {
		var salah []string
		if req.Tanggal > kini.In(helpers.WIB).Format(time.DateOnly) {
			salah = append(salah, "tanggal kegiatan tidak boleh melewati hari ini")
		}
		if uraian == "" {
			salah = append(salah, "uraian kegiatan wajib diisi")
		}
		if capaian == "" {
			salah = append(salah, "capaian wajib diisi")
		}
		if len(salah) > 0 {
			return utils.ErrBadRequest(strings.Join(salah, "; "))
		}
	} else {
		capaian = ""
	}
	l.Tanggal, l.Kehadiran, l.Uraian, l.Capaian = tanggal, req.Kehadiran, uraian, capaian
	return nil
}

// transaksi menjalankan fn, lalu membersihkan storage: berkas baru bila gagal, berkas lama bila berhasil.
func (s *logbookService) transaksi(ctx context.Context, fn func(tx *gorm.DB, baru, lama func(entities.Dokumen)) error) error {
	var tersimpan, terganti []entities.Dokumen
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(tx,
			func(d entities.Dokumen) { tersimpan = append(tersimpan, d) },
			func(d entities.Dokumen) { terganti = append(terganti, d) })
	})
	if err != nil {
		s.dokumen.Hapus(tersimpan...)
		return err
	}
	s.dokumen.Hapus(terganti...)
	return nil
}

func (s *logbookService) respons(ctx context.Context, actor entities.User, id string, err error) (dto.LogbookResponse, error) {
	if err != nil {
		return dto.LogbookResponse{}, err
	}
	l, err := s.repo.Get(ctx, actor, id)
	if err != nil {
		return dto.LogbookResponse{}, err
	}
	return dto.FromLogbook(l), nil
}

func (s *logbookService) Bulan(ctx context.Context, actor entities.User, pendidikID string, awal time.Time) (dto.LogbookBulanResponse, error) {
	p, err := s.repo.GetPegawai(ctx, actor, pendidikID)
	if err != nil {
		return dto.LogbookBulanResponse{}, err
	}
	items, err := s.repo.Bulan(ctx, actor, p.ID, awal)
	if err != nil {
		return dto.LogbookBulanResponse{}, err
	}
	return dto.FromLogbookBulan(p, items), nil
}

func (s *logbookService) Rekap(ctx context.Context, actor entities.User, search string, awal time.Time, offset, limit int) ([]dto.LogbookRekapResponse, int64, error) {
	items, hitungan, total, err := s.repo.Rekap(ctx, actor, search, awal, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]dto.LogbookRekapResponse, 0, len(items))
	for _, p := range items {
		out = append(out, dto.FromLogbookRekap(p, hitungan[p.ID]))
	}
	return out, total, nil
}

func (s *logbookService) Buat(ctx context.Context, actor entities.User, req dto.LogbookBuatRequest) (dto.LogbookResponse, error) {
	l := entities.KinerjaLogbook{ID: uuid.New(), Status: entities.LogbookStatusDraf, DibuatOleh: actor.ID}
	if err := terapkanLogbook(&l, req.LogbookRequest, time.Now()); err != nil {
		return dto.LogbookResponse{}, err
	}
	err := s.transaksi(ctx, func(tx *gorm.DB, baru, _ func(entities.Dokumen)) error {
		p, err := s.kinerja.GetPendidikForUpdate(ctx, tx, actor, req.PendidikID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return utils.ErrBadRequest("pegawai tidak ditemukan di sekolah Anda")
			}
			return err
		}
		if p.StatusKepegawaian != entities.StatusKepegawaianPPPKPW {
			return utils.ErrBadRequest("logbook ini hanya untuk pegawai PPPK Paruh Waktu")
		}
		l.PendidikID, l.SekolahID = p.ID, p.SekolahID
		if req.Bukti != nil {
			doc, err := s.dokumen.Simpan(ctx, tx, req.Bukti, &l.SekolahID, actor.ID)
			if err != nil {
				return err
			}
			baru(doc)
			l.BuktiID = &doc.ID
		}
		if err := s.repo.Create(ctx, tx, &l); err != nil {
			return err
		}
		return aktivitas.Catat(tx, actor.ID, "logbook.buat", "kinerja_logbook", l.ID, req.Tanggal)
	})
	return s.respons(ctx, actor, l.ID.String(), err)
}

// Ubah berlaku untuk draf dan catatan yang dikembalikan Sudin; yang dikembalikan menjadi draf lagi
// supaya ikut pengajuan berikutnya. Catatan Sudin tetap tersimpan sampai diperiksa ulang.
func (s *logbookService) Ubah(ctx context.Context, actor entities.User, id string, req dto.LogbookRequest) (dto.LogbookResponse, error) {
	err := s.transaksi(ctx, func(tx *gorm.DB, baru, lama func(entities.Dokumen)) error {
		l, err := s.repo.GetForUpdate(ctx, tx, actor, id)
		if err != nil {
			return err
		}
		if l.Status != entities.LogbookStatusDraf && l.Status != entities.LogbookStatusPerluPerbaikan {
			return utils.ErrConflict("logbook yang sudah diajukan atau terverifikasi tidak bisa diubah")
		}
		if err := terapkanLogbook(&l, req, time.Now()); err != nil {
			return err
		}
		l.Status = entities.LogbookStatusDraf
		buktiLama := l.Bukti
		if req.Bukti != nil {
			doc, err := s.dokumen.Simpan(ctx, tx, req.Bukti, &l.SekolahID, actor.ID)
			if err != nil {
				return err
			}
			baru(doc)
			l.BuktiID = &doc.ID
		}
		if err := s.repo.Update(ctx, tx, &l); err != nil {
			return err
		}
		if req.Bukti != nil && buktiLama != nil {
			if err := s.repo.HapusDokumen(ctx, tx, buktiLama.ID); err != nil {
				return err
			}
			lama(*buktiLama)
		}
		return aktivitas.Catat(tx, actor.ID, "logbook.ubah", "kinerja_logbook", l.ID, req.Tanggal)
	})
	return s.respons(ctx, actor, id, err)
}

func (s *logbookService) Hapus(ctx context.Context, actor entities.User, id string) error {
	return s.transaksi(ctx, func(tx *gorm.DB, _, lama func(entities.Dokumen)) error {
		l, err := s.repo.GetForUpdate(ctx, tx, actor, id)
		if err != nil {
			return err
		}
		if l.Status != entities.LogbookStatusDraf {
			return utils.ErrConflict("hanya logbook berstatus draf yang bisa dihapus")
		}
		if err := s.repo.Delete(ctx, tx, &l); err != nil {
			return err
		}
		if l.Bukti != nil {
			if err := s.repo.HapusDokumen(ctx, tx, l.Bukti.ID); err != nil {
				return err
			}
			lama(*l.Bukti)
		}
		return aktivitas.Catat(tx, actor.ID, "logbook.hapus", "kinerja_logbook", l.ID,
			fmt.Sprintf("%s · %s", l.Pendidik.Nama, l.Tanggal.Format(time.DateOnly)))
	})
}

// Ajukan mengirim semua draf pada bulan itu. Hari tanpa catatan tidak menghalangi pengajuan.
func (s *logbookService) Ajukan(ctx context.Context, actor entities.User, req dto.LogbookAjukanRequest) (int64, error) {
	awal, err := time.Parse("2006-01", req.Bulan)
	if err != nil {
		return 0, utils.ErrBadRequest("bulan tidak valid")
	}
	p, err := s.repo.GetPegawai(ctx, actor, req.PendidikID)
	if err != nil {
		return 0, err
	}
	var n int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if n, err = s.repo.Ajukan(ctx, tx, actor, p.ID, awal); err != nil {
			return err
		}
		if n == 0 {
			return utils.ErrBadRequest("tidak ada draf logbook untuk diajukan pada bulan ini")
		}
		if err := aktivitas.Catat(tx, actor.ID, "logbook.ajukan", "pendidik", p.ID, fmt.Sprintf("%s: %d catatan", req.Bulan, n)); err != nil {
			return err
		}
		// Operator hanya punya akses ke sekolahnya sendiri, jadi catatan yang diajukan milik sekolah itu.
		staf, err := s.kinerja.StafSudinSekolah(ctx, tx, *actor.SekolahID)
		if err != nil {
			return err
		}
		return s.notifikasi.Kirim(ctx, tx, staf, "Logbook harian menunggu verifikasi",
			fmt.Sprintf("%s · %d catatan logbook %s", p.Nama, n, req.Bulan), tautanLogbook(p.ID, awal))
	})
	return n, err
}

// periksa mengunci catatan yang diajukan, menerapkan fn, lalu menyimpan pemeriksa dan waktunya.
func (s *logbookService) periksa(ctx context.Context, actor entities.User, id, aksi string, fn func(tx *gorm.DB, l *entities.KinerjaLogbook) error) (dto.LogbookResponse, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		l, err := s.repo.GetForUpdate(ctx, tx, actor, id)
		if err != nil {
			return err
		}
		if l.Status != entities.LogbookStatusDiajukan {
			return utils.ErrConflict("hanya logbook berstatus diajukan yang bisa diperiksa")
		}
		now := time.Now()
		l.DiperiksaOleh, l.DiperiksaAt = &actor.ID, &now
		if err := fn(tx, &l); err != nil {
			return err
		}
		if err := s.repo.Update(ctx, tx, &l); err != nil {
			return err
		}
		return aktivitas.Catat(tx, actor.ID, aksi, "kinerja_logbook", l.ID, l.Tanggal.Format(time.DateOnly))
	})
	return s.respons(ctx, actor, id, err)
}

func (s *logbookService) Setujui(ctx context.Context, actor entities.User, id string, req dto.LogbookSetujuiRequest) (dto.LogbookResponse, error) {
	return s.periksa(ctx, actor, id, "logbook.setujui", func(_ *gorm.DB, l *entities.KinerjaLogbook) error {
		if l.Kehadiran == entities.LogbookHadir {
			if req.Nilai == nil {
				return utils.ErrBadRequest("nilai wajib diisi 1–5")
			}
			l.Nilai = req.Nilai
		}
		l.Status, l.Catatan = entities.LogbookStatusTerverifikasi, ""
		return nil
	})
}

func (s *logbookService) Kembalikan(ctx context.Context, actor entities.User, id string, req dto.LogbookKembalikanRequest) (dto.LogbookResponse, error) {
	catatan := strings.TrimSpace(req.Catatan)
	if catatan == "" {
		return dto.LogbookResponse{}, utils.ErrBadRequest("catatan wajib diisi")
	}
	return s.periksa(ctx, actor, id, "logbook.kembalikan", func(tx *gorm.DB, l *entities.KinerjaLogbook) error {
		l.Status, l.Catatan = entities.LogbookStatusPerluPerbaikan, catatan
		operator, err := s.kinerja.OperatorSekolah(ctx, tx, l.SekolahID)
		if err != nil {
			return err
		}
		return s.notifikasi.Kirim(ctx, tx, operator, "Logbook harian perlu perbaikan",
			fmt.Sprintf("%s · %s: %s", l.Pendidik.Nama, l.Tanggal.Format("02-01-2006"), catatan),
			tautanLogbook(l.PendidikID, l.Tanggal))
	})
}

func tautanLogbook(pendidikID uuid.UUID, tanggal time.Time) string {
	return "/kinerja-p3k/logbook/" + pendidikID.String() + "?bulan=" + tanggal.Format("2006-01")
}
