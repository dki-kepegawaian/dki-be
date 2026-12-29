package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/akses"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/aktivitas"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/constants"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/impor"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/wilayah"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type Filter struct {
	Search  string
	Jenjang string
	Offset  int
	Limit   int
}

type SekolahRepository interface {
	List(ctx context.Context, actor entities.User, f Filter) ([]entities.Sekolah, int64, error)
	GetByID(ctx context.Context, actor entities.User, id string) (entities.Sekolah, error)
	// Profil: data sekolah, kontak Sudin, jumlah guru per status, operator, dan petugas Sudin (H5).
	Profil(ctx context.Context, actor entities.User, id string) (Profil, error)
	// Tambah: staf selalu di Sudin-nya sendiri; admin boleh memilih Sudin.
	Tambah(ctx context.Context, actor entities.User, d TambahData) (entities.Sekolah, error)
	Ubah(ctx context.Context, actor entities.User, id string, d UbahData) (entities.Sekolah, error)
	Templat(ctx context.Context, actor entities.User, sudinID string) ([]byte, error)
	Impor(ctx context.Context, actor entities.User, d ImporData) (impor.Response, error)
	// ListSudin: admin semua Sudin, peran lain Sudin-nya sendiri.
	ListSudin(ctx context.Context, actor entities.User) ([]entities.Sudin, error)
	// UbahKontakSudin: staf hanya Sudin-nya sendiri; di luar itu ErrRecordNotFound.
	UbahKontakSudin(ctx context.Context, actor entities.User, id string, d KontakData) (entities.Sudin, error)
}

type Profil struct {
	entities.Sekolah
	// JumlahGuru dan GuruPerStatus tidak menghitung tendik.
	JumlahGuru    int64            `json:"jumlah_guru"`
	JumlahTendik  int64            `json:"jumlah_tendik"`
	GuruPerStatus map[string]int64 `json:"guru_per_status"`
	Operator      []string         `json:"operator"`
	PetugasSudin  []string         `json:"petugas_sudin"`
}

type TambahData struct {
	SudinID       string `json:"sudin_id" binding:"omitempty,uuid"`
	NPSN          string `json:"npsn" binding:"required,number,len=8"`
	Nama          string `json:"nama" binding:"required,max=150"`
	Jenjang       string `json:"jenjang" binding:"required,oneof=PAUD SD SMP SMA SMK SLB"`
	KepalaSekolah string `json:"kepala_sekolah" binding:"max=150"`
	Kecamatan     string `json:"kecamatan" binding:"max=100"`
	Alamat        string `json:"alamat" binding:"max=500"`
}

type UbahData struct {
	// NPSN dan jenjang dipakai mencocokkan impor dan menghitung Anjab: hanya admin yang boleh menggantinya.
	// Kosong berarti tidak diubah.
	NPSN          string `json:"npsn" binding:"omitempty,number,len=8"`
	Jenjang       string `json:"jenjang" binding:"omitempty,oneof=PAUD SD SMP SMA SMK SLB"`
	Nama          string `json:"nama" binding:"required,max=150"`
	KepalaSekolah string `json:"kepala_sekolah" binding:"max=150"`
	Kecamatan     string `json:"kecamatan" binding:"max=100"`
	Alamat        string `json:"alamat" binding:"max=500"`
}

type KontakData struct {
	KontakUnit    string `json:"kontak_unit" binding:"max=150"`
	KontakTelepon string `json:"kontak_telepon" binding:"max=30"`
	KontakEmail   string `json:"kontak_email" binding:"omitempty,email,max=255"`
	JamLayanan    string `json:"jam_layanan" binding:"max=100"`
}

type sekolahRepository struct {
	db *gorm.DB
}

func NewSekolahRepository(db *gorm.DB) SekolahRepository {
	return &sekolahRepository{db: db}
}

func (r *sekolahRepository) List(ctx context.Context, actor entities.User, f Filter) ([]entities.Sekolah, int64, error) {
	q := r.db.WithContext(ctx).Model(&entities.Sekolah{}).Scopes(akses.Scope(actor, "sekolah.id"))
	if f.Search != "" {
		q = q.Where("(nama ILIKE ? OR npsn = ?)", "%"+f.Search+"%", f.Search)
	}
	if f.Jenjang != "" {
		q = q.Where("jenjang = ?", f.Jenjang)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []entities.Sekolah
	err := q.Preload("Sudin").Order("nama ASC, id").Offset(f.Offset).Limit(f.Limit).Find(&items).Error
	return items, total, err
}

func (r *sekolahRepository) GetByID(ctx context.Context, actor entities.User, id string) (entities.Sekolah, error) {
	var s entities.Sekolah
	if _, err := uuid.Parse(id); err != nil {
		return s, gorm.ErrRecordNotFound
	}
	err := r.db.WithContext(ctx).Scopes(akses.Scope(actor, "sekolah.id")).Preload("Sudin").Take(&s, "sekolah.id = ?", id).Error
	return s, err
}

func (r *sekolahRepository) Profil(ctx context.Context, actor entities.User, id string) (Profil, error) {
	s, err := r.GetByID(ctx, actor, id)
	if err != nil {
		return Profil{}, err
	}
	p := Profil{Sekolah: s, GuruPerStatus: map[string]int64{}, Operator: []string{}, PetugasSudin: []string{}}
	db := r.db.WithContext(ctx)
	var rows []struct {
		Status string
		Tendik bool
		Jumlah int64
	}
	if err := db.Model(&entities.Pendidik{}).Select("status_kepegawaian AS status, kategori = ? AS tendik, COUNT(*) AS jumlah", entities.KategoriTendik).
		Where("sekolah_id = ?", s.ID).Group("status, tendik").Scan(&rows).Error; err != nil {
		return Profil{}, err
	}
	for _, x := range rows {
		if x.Tendik {
			p.JumlahTendik += x.Jumlah
			continue
		}
		p.GuruPerStatus[x.Status] = x.Jumlah
		p.JumlahGuru += x.Jumlah
	}
	// Data pendidik berkategori kepala sekolah lebih mutakhir daripada nama yang diketik di profil.
	var kepsek []string
	if err := db.Model(&entities.Pendidik{}).Where("sekolah_id = ? AND kategori = ?", s.ID, entities.KategoriKepalaSekolah).
		Order("updated_at DESC, id").Limit(1).Pluck("nama", &kepsek).Error; err != nil {
		return Profil{}, err
	}
	if len(kepsek) > 0 {
		p.KepalaSekolah = kepsek[0]
	}
	akun := db.Model(&entities.User{}).Where("is_aktif = ?", true).Order("name ASC").Limit(20)
	if err := akun.Session(&gorm.Session{}).Where("role = ? AND sekolah_id = ?", constants.ENUM_ROLE_OPERATOR_SEKOLAH, s.ID).
		Pluck("name", &p.Operator).Error; err != nil {
		return Profil{}, err
	}
	err = akun.Session(&gorm.Session{}).Where("role = ? AND sudin_id = ?", constants.ENUM_ROLE_STAF_SUDIN, s.SudinID).
		Pluck("name", &p.PetugasSudin).Error
	return p, err
}

func galatSimpan(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return utils.ErrConflict("NPSN sudah terdaftar")
		case "23503":
			return utils.ErrBadRequest("Sudin tidak ditemukan")
		}
	}
	return err
}

// sudinTujuan: staf selalu Sudin-nya sendiri; admin tanpa pilihan memakai Sudin bawaan.
func sudinTujuan(db *gorm.DB, actor entities.User, pilihan string) (uuid.UUID, error) {
	if actor.Role != constants.ENUM_ROLE_ADMIN {
		if actor.SudinID == nil {
			return uuid.Nil, utils.ErrForbidden("akun Anda belum terhubung ke Sudin")
		}
		return *actor.SudinID, nil
	}
	if pilihan == "" {
		return akses.SudinBawaan(db)
	}
	id, err := uuid.Parse(pilihan)
	if err != nil {
		return uuid.Nil, utils.ErrBadRequest("sudin id tidak valid")
	}
	return id, nil
}

func (r *sekolahRepository) Tambah(ctx context.Context, actor entities.User, d TambahData) (entities.Sekolah, error) {
	s := entities.Sekolah{
		NPSN: d.NPSN, Nama: strings.TrimSpace(d.Nama), Jenjang: d.Jenjang,
		KepalaSekolah: strings.TrimSpace(d.KepalaSekolah), Kecamatan: strings.TrimSpace(d.Kecamatan), Alamat: strings.TrimSpace(d.Alamat),
	}
	if s.Nama == "" {
		return s, utils.ErrBadRequest("nama wajib diisi")
	}
	sudinID, err := sudinTujuan(r.db.WithContext(ctx), actor, d.SudinID)
	if err != nil {
		return s, err
	}
	s.SudinID = sudinID
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&s).Error; err != nil {
			return galatSimpan(err)
		}
		return aktivitas.Catat(tx, actor.ID, "sekolah.tambah", "sekolah", s.ID, s.NPSN+" "+s.Nama)
	})
	if err != nil {
		return s, err
	}
	return r.GetByID(ctx, actor, s.ID.String())
}

func (r *sekolahRepository) ListSudin(ctx context.Context, actor entities.User) ([]entities.Sudin, error) {
	q := r.db.WithContext(ctx).Order("nama ASC")
	if actor.Role != constants.ENUM_ROLE_ADMIN {
		q = q.Where("id = ?", actor.SudinID)
	}
	items := []entities.Sudin{}
	err := q.Find(&items).Error
	for i := range items {
		items[i].Kecamatan = wilayah.Kecamatan[items[i].Kode]
	}
	return items, err
}

func (r *sekolahRepository) Ubah(ctx context.Context, actor entities.User, id string, d UbahData) (entities.Sekolah, error) {
	s, err := r.GetByID(ctx, actor, id)
	if err != nil {
		return s, err
	}
	nama := strings.TrimSpace(d.Nama)
	if nama == "" {
		return s, utils.ErrBadRequest("nama wajib diisi")
	}
	npsn, jenjang := s.NPSN, s.Jenjang
	if d.NPSN != "" {
		npsn = d.NPSN
	}
	if d.Jenjang != "" {
		jenjang = d.Jenjang
	}
	if actor.Role != constants.ENUM_ROLE_ADMIN && (npsn != s.NPSN || jenjang != s.Jenjang) {
		return s, utils.ErrForbidden("NPSN dan jenjang hanya bisa diubah admin")
	}
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&entities.Sekolah{}).Where("id = ?", s.ID).Updates(map[string]any{
			"npsn": npsn, "nama": nama, "jenjang": jenjang,
			"kepala_sekolah": strings.TrimSpace(d.KepalaSekolah), "kecamatan": strings.TrimSpace(d.Kecamatan),
			"alamat": strings.TrimSpace(d.Alamat), "updated_at": time.Now(),
		}).Error; err != nil {
			return galatSimpan(err)
		}
		return aktivitas.Catat(tx, actor.ID, "sekolah.ubah", "sekolah", s.ID, s.Nama)
	})
	if err != nil {
		return s, err
	}
	return r.GetByID(ctx, actor, id)
}

func (r *sekolahRepository) UbahKontakSudin(ctx context.Context, actor entities.User, id string, d KontakData) (entities.Sudin, error) {
	var s entities.Sudin
	sid, err := uuid.Parse(id)
	if err != nil || (actor.Role != constants.ENUM_ROLE_ADMIN && (actor.SudinID == nil || *actor.SudinID != sid)) {
		return s, gorm.ErrRecordNotFound
	}
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Take(&s, "id = ?", sid).Error; err != nil {
			return err
		}
		s.KontakUnit, s.KontakTelepon, s.KontakEmail, s.JamLayanan = d.KontakUnit, d.KontakTelepon, d.KontakEmail, d.JamLayanan
		if err := tx.Save(&s).Error; err != nil {
			return err
		}
		return aktivitas.Catat(tx, actor.ID, "sudin.ubah_kontak", "sudin", s.ID, s.Nama)
	})
	return s, err
}
