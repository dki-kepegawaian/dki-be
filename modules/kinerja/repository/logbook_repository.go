package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/modules/kinerja/dto"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/akses"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type LogbookRepository interface {
	Create(ctx context.Context, tx *gorm.DB, l *entities.KinerjaLogbook) error
	Update(ctx context.Context, tx *gorm.DB, l *entities.KinerjaLogbook) error
	Delete(ctx context.Context, tx *gorm.DB, l *entities.KinerjaLogbook) error
	HapusDokumen(ctx context.Context, tx *gorm.DB, id uuid.UUID) error
	// GetForUpdate mengunci satu catatan dalam scope actor.
	GetForUpdate(ctx context.Context, tx *gorm.DB, actor entities.User, id string) (entities.KinerjaLogbook, error)
	Get(ctx context.Context, actor entities.User, id string) (entities.KinerjaLogbook, error)
	// GetPegawai mengembalikan pegawai dalam scope, atau yang logbooknya ada dalam scope (sudah pindah).
	GetPegawai(ctx context.Context, actor entities.User, id string) (entities.Pendidik, error)
	Bulan(ctx context.Context, actor entities.User, pendidikID uuid.UUID, awal time.Time) ([]entities.KinerjaLogbook, error)
	// Ajukan mengubah semua draf pada bulan itu menjadi diajukan dan mengembalikan jumlahnya.
	Ajukan(ctx context.Context, tx *gorm.DB, actor entities.User, pendidikID uuid.UUID, awal time.Time) (int64, error)
	// Rekap: pegawai dengan catatan yang menunggu verifikasi tampil lebih dulu.
	Rekap(ctx context.Context, actor entities.User, search string, awal time.Time, offset, limit int) ([]entities.Pendidik, map[uuid.UUID]dto.LogbookHitungan, int64, error)
}

type logbookRepository struct {
	db *gorm.DB
}

func NewLogbookRepository(db *gorm.DB) LogbookRepository {
	return &logbookRepository{db: db}
}

const logbookSekolah = "kinerja_logbook.sekolah_id"

func hariGanda(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return utils.ErrConflict("pegawai sudah punya catatan logbook pada tanggal ini")
	}
	return err
}

func dalamBulan(awal time.Time) func(*gorm.DB) *gorm.DB {
	return func(q *gorm.DB) *gorm.DB {
		return q.Where("kinerja_logbook.tanggal >= ? AND kinerja_logbook.tanggal < ?",
			awal.Format(time.DateOnly), awal.AddDate(0, 1, 0).Format(time.DateOnly))
	}
}

func (r *logbookRepository) Create(ctx context.Context, tx *gorm.DB, l *entities.KinerjaLogbook) error {
	return hariGanda(tx.WithContext(ctx).Omit(clause.Associations).Create(l).Error)
}

func (r *logbookRepository) Update(ctx context.Context, tx *gorm.DB, l *entities.KinerjaLogbook) error {
	return hariGanda(tx.WithContext(ctx).Omit(clause.Associations).Save(l).Error)
}

func (r *logbookRepository) Delete(ctx context.Context, tx *gorm.DB, l *entities.KinerjaLogbook) error {
	return tx.WithContext(ctx).Delete(l).Error
}

func (r *logbookRepository) HapusDokumen(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	return tx.WithContext(ctx).Delete(&entities.Dokumen{}, "id = ?", id).Error
}

func (r *logbookRepository) GetForUpdate(ctx context.Context, tx *gorm.DB, actor entities.User, id string) (entities.KinerjaLogbook, error) {
	return r.get(ctx, tx.Clauses(clause.Locking{Strength: "UPDATE", Table: clause.Table{Name: "kinerja_logbook"}}), actor, id)
}

func (r *logbookRepository) Get(ctx context.Context, actor entities.User, id string) (entities.KinerjaLogbook, error) {
	return r.get(ctx, r.db, actor, id)
}

func (r *logbookRepository) get(ctx context.Context, db *gorm.DB, actor entities.User, id string) (entities.KinerjaLogbook, error) {
	var l entities.KinerjaLogbook
	if _, err := uuid.Parse(id); err != nil {
		return l, gorm.ErrRecordNotFound
	}
	err := db.WithContext(ctx).Scopes(akses.Scope(actor, logbookSekolah)).
		Preload("Pendidik").Preload("Bukti").Take(&l, "kinerja_logbook.id = ?", id).Error
	return l, err
}

func (r *logbookRepository) GetPegawai(ctx context.Context, actor entities.User, id string) (entities.Pendidik, error) {
	var p entities.Pendidik
	if _, err := uuid.Parse(id); err != nil {
		return p, gorm.ErrRecordNotFound
	}
	terdaftar := r.db.Model(&entities.Pendidik{}).Select("pendidik.id").Scopes(akses.Scope(actor, "pendidik.sekolah_id")).
		Where("pendidik.status_kepegawaian = ?", entities.StatusKepegawaianPPPKPW)
	tercatat := r.db.Model(&entities.KinerjaLogbook{}).Select("kinerja_logbook.pendidik_id").Scopes(akses.Scope(actor, logbookSekolah))
	err := r.db.WithContext(ctx).Preload("Sekolah").
		Where("(pendidik.id IN (?) OR pendidik.id IN (?))", terdaftar, tercatat).
		Take(&p, "pendidik.id = ?", id).Error
	return p, err
}

func (r *logbookRepository) Bulan(ctx context.Context, actor entities.User, pendidikID uuid.UUID, awal time.Time) ([]entities.KinerjaLogbook, error) {
	var items []entities.KinerjaLogbook
	err := r.db.WithContext(ctx).Scopes(akses.Scope(actor, logbookSekolah), dalamBulan(awal)).
		Where("kinerja_logbook.pendidik_id = ?", pendidikID).Preload("Bukti").
		Order("kinerja_logbook.tanggal DESC").Find(&items).Error
	return items, err
}

func (r *logbookRepository) Ajukan(ctx context.Context, tx *gorm.DB, actor entities.User, pendidikID uuid.UUID, awal time.Time) (int64, error) {
	res := tx.WithContext(ctx).Model(&entities.KinerjaLogbook{}).
		Scopes(akses.Scope(actor, logbookSekolah), dalamBulan(awal)).
		Where("kinerja_logbook.pendidik_id = ? AND kinerja_logbook.status = ?", pendidikID, entities.LogbookStatusDraf).
		Update("status", entities.LogbookStatusDiajukan)
	return res.RowsAffected, res.Error
}

func (r *logbookRepository) Rekap(ctx context.Context, actor entities.User, search string, awal time.Time, offset, limit int) ([]entities.Pendidik, map[uuid.UUID]dto.LogbookHitungan, int64, error) {
	catatan := func() *gorm.DB {
		return r.db.WithContext(ctx).Model(&entities.KinerjaLogbook{}).
			Scopes(akses.Scope(actor, logbookSekolah), dalamBulan(awal))
	}
	terdaftar := r.db.Model(&entities.Pendidik{}).Select("pendidik.id").Scopes(akses.Scope(actor, "pendidik.sekolah_id")).
		Where("pendidik.status_kepegawaian = ?", entities.StatusKepegawaianPPPKPW)
	q := r.db.WithContext(ctx).Model(&entities.Pendidik{}).
		Where("(pendidik.id IN (?) OR pendidik.id IN (?))", terdaftar, catatan().Select("kinerja_logbook.pendidik_id"))
	if search != "" {
		q = q.Where("pendidik.nama ILIKE ?", "%"+search+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, nil, 0, err
	}
	menunggu := catatan().Select("kinerja_logbook.pendidik_id, COUNT(*) AS jumlah").
		Where("kinerja_logbook.status = ?", entities.LogbookStatusDiajukan).Group("kinerja_logbook.pendidik_id")
	var items []entities.Pendidik
	if err := q.Select("pendidik.*").Joins("LEFT JOIN (?) AS menunggu ON menunggu.pendidik_id = pendidik.id", menunggu).
		Preload("Sekolah").Order("COALESCE(menunggu.jumlah, 0) DESC, pendidik.nama ASC, pendidik.id").
		Offset(offset).Limit(limit).Find(&items).Error; err != nil {
		return nil, nil, 0, err
	}
	out := map[uuid.UUID]dto.LogbookHitungan{}
	if len(items) == 0 {
		return items, out, total, nil
	}
	ids := make([]uuid.UUID, 0, len(items))
	for _, p := range items {
		ids = append(ids, p.ID)
	}
	var rows []struct {
		PendidikID uuid.UUID
		dto.LogbookHitungan
	}
	err := catatan().Where("kinerja_logbook.pendidik_id IN ?", ids).Group("kinerja_logbook.pendidik_id").
		Select(`kinerja_logbook.pendidik_id,
			COUNT(*) FILTER (WHERE kehadiran = 'hadir') AS hadir,
			COUNT(*) FILTER (WHERE kehadiran = 'izin') AS izin,
			COUNT(*) FILTER (WHERE kehadiran = 'cuti') AS cuti,
			COUNT(*) FILTER (WHERE kehadiran = 'sakit') AS sakit,
			COUNT(*) FILTER (WHERE kehadiran = 'libur') AS libur,
			COUNT(*) FILTER (WHERE status = 'draf') AS draf,
			COUNT(*) FILTER (WHERE status = 'diajukan') AS diajukan,
			COUNT(*) FILTER (WHERE status = 'perlu_perbaikan') AS perlu_perbaikan,
			COUNT(*) FILTER (WHERE status = 'terverifikasi') AS terverifikasi,
			ROUND(AVG(nilai) FILTER (WHERE status = 'terverifikasi'), 1) AS rata_nilai`).
		Scan(&rows).Error
	for _, row := range rows {
		out[row.PendidikID] = row.LogbookHitungan
	}
	return items, out, total, err
}
