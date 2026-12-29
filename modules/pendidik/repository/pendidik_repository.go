package repository

import (
	"context"
	"strings"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/akses"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/arsipkan"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Filter struct {
	Search            string
	SekolahID         string
	StatusKepegawaian string
	Kategori          string
	Offset            int
	Limit             int
}

type PendidikRepository interface {
	List(ctx context.Context, actor entities.User, f Filter) ([]entities.Pendidik, int64, error)
	GetByID(ctx context.Context, actor entities.User, id string) (entities.Pendidik, error)
	Save(ctx context.Context, p *entities.Pendidik) error
	// SekolahByNPSN memetakan NPSN ke id sekolah yang boleh diakses actor.
	SekolahByNPSN(ctx context.Context, actor entities.User, npsn []string) (map[string]uuid.UUID, error)
	// Terdaftar: guru dengan salah satu NIP di mana pun, dan guru tanpa NIP di sekolah tersebut.
	Terdaftar(ctx context.Context, nip []string, sekolah map[string]uuid.UUID) ([]entities.Pendidik, error)
	TambahBanyak(ctx context.Context, items []entities.Pendidik) error
}

type pendidikRepository struct {
	db *gorm.DB
}

func NewPendidikRepository(db *gorm.DB) PendidikRepository {
	return &pendidikRepository{db: db}
}

func (r *pendidikRepository) List(ctx context.Context, actor entities.User, f Filter) ([]entities.Pendidik, int64, error) {
	q := r.db.WithContext(ctx).Model(&entities.Pendidik{}).Scopes(akses.Scope(actor, "pendidik.sekolah_id"))
	if f.Search != "" {
		q = q.Where("(pendidik.nama ILIKE ? OR pendidik.nip LIKE ?)", "%"+f.Search+"%", f.Search+"%")
	}
	if f.SekolahID != "" {
		q = q.Where("pendidik.sekolah_id = ?", f.SekolahID)
	}
	if f.StatusKepegawaian != "" {
		q = q.Where("pendidik.status_kepegawaian IN ?", strings.Split(f.StatusKepegawaian, ","))
	}
	if f.Kategori != "" {
		q = q.Where("pendidik.kategori = ?", f.Kategori)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []entities.Pendidik
	err := q.Preload("Sekolah").Order("pendidik.nama ASC, pendidik.id").Offset(f.Offset).Limit(f.Limit).Find(&items).Error
	return items, total, err
}

func (r *pendidikRepository) GetByID(ctx context.Context, actor entities.User, id string) (entities.Pendidik, error) {
	var p entities.Pendidik
	if _, err := uuid.Parse(id); err != nil {
		return p, gorm.ErrRecordNotFound
	}
	err := r.db.WithContext(ctx).Scopes(akses.Scope(actor, "pendidik.sekolah_id")).
		Preload("Sekolah").Take(&p, "pendidik.id = ?", id).Error
	return p, err
}

// Save menyimpan pendidik; arsipnya ikut pindah bila sekolahnya berubah.
func (r *pendidikRepository) Save(ctx context.Context, p *entities.Pendidik) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Sekolah").Save(p).Error; err != nil {
			return err
		}
		return arsipkan.IkutPindah(tx, p.ID, p.SekolahID)
	})
}

func (r *pendidikRepository) SekolahByNPSN(ctx context.Context, actor entities.User, npsn []string) (map[string]uuid.UUID, error) {
	var items []entities.Sekolah
	err := r.db.WithContext(ctx).Scopes(akses.Scope(actor, "sekolah.id")).Where("npsn IN ?", npsn).Find(&items).Error
	out := make(map[string]uuid.UUID, len(items))
	for _, s := range items {
		out[s.NPSN] = s.ID
	}
	return out, err
}

func (r *pendidikRepository) Terdaftar(ctx context.Context, nip []string, sekolah map[string]uuid.UUID) ([]entities.Pendidik, error) {
	ids := make([]uuid.UUID, 0, len(sekolah))
	for _, id := range sekolah {
		ids = append(ids, id)
	}
	var items []entities.Pendidik
	err := r.db.WithContext(ctx).Select("nip", "nama", "sekolah_id").
		Where("nip IN ? OR (nip IS NULL AND sekolah_id IN ?)", nip, ids).Find(&items).Error
	return items, err
}

func (r *pendidikRepository) TambahBanyak(ctx context.Context, items []entities.Pendidik) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.CreateInBatches(&items, 500).Error
	})
}
