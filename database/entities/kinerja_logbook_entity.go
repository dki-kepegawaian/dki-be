package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	LogbookStatusDraf           = "draf"
	LogbookStatusDiajukan       = "diajukan"
	LogbookStatusPerluPerbaikan = "perlu_perbaikan"
	LogbookStatusTerverifikasi  = "terverifikasi"

	LogbookHadir = "hadir"
)

// KinerjaLogbook adalah catatan satu hari seorang pegawai PPPK Paruh Waktu: kegiatan bila hadir,
// atau keterangan izin, cuti, sakit, dan libur. Tidak memengaruhi KinerjaPenilaian.
type KinerjaLogbook struct {
	ID         uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	PendidikID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_kinerja_logbook_hari" json:"pendidik_id"`
	Tanggal    time.Time `gorm:"type:date;not null;uniqueIndex:idx_kinerja_logbook_hari" json:"tanggal"`
	SekolahID  uuid.UUID `gorm:"type:uuid;not null;index:idx_kinerja_logbook_sekolah" json:"sekolah_id"`
	Kehadiran  string    `gorm:"type:varchar(10);not null" json:"kehadiran"` // hadir, izin, cuti, sakit, libur
	Uraian     string    `gorm:"type:text" json:"uraian"`
	Capaian    string    `gorm:"type:text" json:"capaian"`
	Status     string    `gorm:"type:varchar(20);not null" json:"status"`

	BuktiID *uuid.UUID `gorm:"type:uuid" json:"bukti_id"`
	// Nilai 1–5 dari staf Sudin; kosong untuk hari tidak aktif.
	Nilai         *int       `json:"nilai"`
	Catatan       string     `gorm:"type:text" json:"catatan"`
	DibuatOleh    uuid.UUID  `gorm:"type:uuid;not null" json:"dibuat_oleh"`
	DiperiksaOleh *uuid.UUID `gorm:"type:uuid" json:"diperiksa_oleh"`
	DiperiksaAt   *time.Time `gorm:"type:timestamp with time zone" json:"diperiksa_at"`

	Pendidik  *Pendidik `gorm:"foreignKey:PendidikID;constraint:OnDelete:RESTRICT" json:"-"`
	Sekolah   *Sekolah  `gorm:"foreignKey:SekolahID;constraint:OnDelete:RESTRICT" json:"-"`
	Bukti     *Dokumen  `gorm:"foreignKey:BuktiID" json:"-"`
	Pembuat   *User     `gorm:"foreignKey:DibuatOleh" json:"-"`
	Pemeriksa *User     `gorm:"foreignKey:DiperiksaOleh" json:"-"`

	Timestamp
}

func (KinerjaLogbook) TableName() string { return "kinerja_logbook" }

func (l *KinerjaLogbook) BeforeCreate(_ *gorm.DB) error {
	if l.ID == uuid.Nil {
		l.ID = uuid.New()
	}
	return nil
}
