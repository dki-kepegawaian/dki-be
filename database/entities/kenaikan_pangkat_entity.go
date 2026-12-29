package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	KPStatusDiajukan       = "diajukan"
	KPStatusPerluPerbaikan = "perlu_perbaikan"
	KPStatusTerverifikasi  = "terverifikasi"
	KPStatusDiusulkanKeBKD = "diusulkan_ke_bkd"
	KPStatusSelesai        = "selesai"
	KPStatusDitolakBKD     = "ditolak_bkd"
	KPStatusDibatalkan     = "dibatalkan"
)

const (
	KPTipeBerkas  = "berkas"
	KPTipeTeks    = "teks"
	KPTipeAngka   = "angka"
	KPTipeTanggal = "tanggal"
)

// KPSyarat adalah satu isian formulir kenaikan pangkat yang diatur Sudin.
type KPSyarat struct {
	Kode  string `json:"kode"`
	Label string `json:"label"`
	Tipe  string `json:"tipe"`
	Wajib bool   `json:"wajib"`
}

// KPSyaratBawaan dipakai selama Sudin belum mengubah pengaturan (6 berkas, Figma K2),
// dan oleh pengajuan yang dibuat sebelum persyaratan bisa diatur.
var KPSyaratBawaan = []KPSyarat{
	{"sk_pangkat_terakhir", "SK pangkat terakhir", KPTipeBerkas, true},
	{"skp_2_tahun", "SKP 2 tahun terakhir", KPTipeBerkas, true},
	{"pak", "PAK (Penetapan Angka Kredit)", KPTipeBerkas, true},
	{"ijazah_transkrip", "Ijazah & transkrip terakhir", KPTipeBerkas, true},
	{"sertifikat_pendidik", "Sertifikat pendidik atau surat keterangan belum bersertifikat pendidik", KPTipeBerkas, true},
	{"pengantar_kepsek", "Surat pengantar kepala sekolah", KPTipeBerkas, true},
}

// KPTahunBawaan adalah masa kerja minimal di golongan sekarang sebelum diatur Sudin (K1).
const KPTahunBawaan = 4

// KPDaftarBerkas mengambil persyaratan yang berupa berkas.
func KPDaftarBerkas(syarat []KPSyarat, hanyaWajib bool) []JenisBerkas {
	var out []JenisBerkas
	for _, s := range syarat {
		if s.Tipe == KPTipeBerkas && (s.Wajib || !hanyaWajib) {
			out = append(out, JenisBerkas{s.Kode, s.Label, "Persyaratan"})
		}
	}
	return out
}

// KenaikanPangkatPengaturan hanya punya satu baris (id 1).
type KenaikanPangkatPengaturan struct {
	ID              int        `gorm:"primaryKey;autoIncrement:false" json:"-"`
	TahunDiGolongan int        `gorm:"not null" json:"tahun_di_golongan"`
	Persyaratan     []KPSyarat `gorm:"type:jsonb;serializer:json;not null" json:"persyaratan"`
	DiubahOleh      uuid.UUID  `gorm:"type:uuid;not null" json:"-"`
	UpdatedAt       time.Time  `gorm:"type:timestamp with time zone" json:"-"`
}

func (KenaikanPangkatPengaturan) TableName() string { return "kenaikan_pangkat_pengaturan" }

// PangkatPNS memetakan golongan ruang PNS ke nama pangkat, urut dari terendah.
var PangkatPNS = []struct{ Golongan, Pangkat string }{
	{"I/a", "Juru Muda"}, {"I/b", "Juru Muda Tk. I"}, {"I/c", "Juru"}, {"I/d", "Juru Tk. I"},
	{"II/a", "Pengatur Muda"}, {"II/b", "Pengatur Muda Tk. I"}, {"II/c", "Pengatur"}, {"II/d", "Pengatur Tk. I"},
	{"III/a", "Penata Muda"}, {"III/b", "Penata Muda Tk. I"}, {"III/c", "Penata"}, {"III/d", "Penata Tk. I"},
	{"IV/a", "Pembina"}, {"IV/b", "Pembina Tk. I"}, {"IV/c", "Pembina Utama Muda"}, {"IV/d", "Pembina Utama Madya"},
	{"IV/e", "Pembina Utama"},
}

type KenaikanPangkat struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Nomor        string    `gorm:"type:varchar(20);uniqueIndex;not null" json:"nomor"`
	PendidikID   uuid.UUID `gorm:"type:uuid;not null;index" json:"pendidik_id"`
	SekolahID    uuid.UUID `gorm:"type:uuid;not null;index" json:"sekolah_id"`
	DiajukanOleh uuid.UUID `gorm:"type:uuid;not null" json:"diajukan_oleh"`
	Periode      time.Time `gorm:"type:date;not null;index" json:"periode"` // 1 April atau 1 Oktober
	PangkatLama  string    `gorm:"type:varchar(50)" json:"pangkat_lama"`
	GolonganLama string    `gorm:"type:varchar(10);not null" json:"golongan_lama"`
	PangkatBaru  string    `gorm:"type:varchar(50);not null" json:"pangkat_baru"`
	GolonganBaru string    `gorm:"type:varchar(10);not null" json:"golongan_baru"`
	Status       string    `gorm:"type:varchar(30);not null;index" json:"status"`

	// Persyaratan yang berlaku saat diajukan, supaya perubahan pengaturan tidak mengubah pengajuan
	// berjalan; null = KPSyaratBawaan. Isian: kode -> nilai untuk persyaratan selain berkas.
	Persyaratan []KPSyarat        `gorm:"type:jsonb;serializer:json" json:"persyaratan"`
	Isian       map[string]string `gorm:"type:jsonb;serializer:json" json:"isian"`

	// K3: verifikasi berkas
	DiverifikasiOleh *uuid.UUID `gorm:"type:uuid" json:"diverifikasi_oleh"`
	DiverifikasiAt   *time.Time `gorm:"type:timestamp with time zone" json:"diverifikasi_at"`

	// K4: pengiriman ke BKD (di luar sistem, dicatat per batch)
	NomorSuratPengantar string     `gorm:"type:varchar(100)" json:"nomor_surat_pengantar"`
	TanggalKirim        *time.Time `gorm:"type:date" json:"tanggal_kirim"`
	CaraKirim           string     `gorm:"type:varchar(100)" json:"cara_kirim"`
	BuktiKirimID        *uuid.UUID `gorm:"type:uuid" json:"bukti_kirim_id"`
	CatatanKirim        string     `gorm:"type:text" json:"catatan_kirim"`
	DikirimOleh         *uuid.UUID `gorm:"type:uuid" json:"dikirim_oleh"`

	// K5: SK dari BKD; pangkat pendidik diperbarui
	NomorSK     string     `gorm:"column:nomor_sk;type:varchar(100)" json:"nomor_sk"`
	TanggalSK   *time.Time `gorm:"column:tanggal_sk;type:date" json:"tanggal_sk"`
	TMTPangkat  *time.Time `gorm:"column:tmt_pangkat;type:date" json:"tmt_pangkat"`
	SKID        *uuid.UUID `gorm:"column:sk_id;type:uuid" json:"sk_id"`
	SelesaiOleh *uuid.UUID `gorm:"type:uuid" json:"selesai_oleh"`
	SelesaiAt   *time.Time `gorm:"type:timestamp with time zone" json:"selesai_at"`

	Pendidik   *Pendidik                `gorm:"foreignKey:PendidikID;constraint:OnDelete:RESTRICT" json:"pendidik,omitempty"`
	Sekolah    *Sekolah                 `gorm:"foreignKey:SekolahID;constraint:OnDelete:RESTRICT" json:"sekolah,omitempty"`
	Pengaju    *User                    `gorm:"foreignKey:DiajukanOleh" json:"-"`
	BuktiKirim *Dokumen                 `gorm:"foreignKey:BuktiKirimID" json:"-"`
	SK         *Dokumen                 `gorm:"foreignKey:SKID" json:"-"`
	Berkas     []KenaikanPangkatBerkas  `gorm:"foreignKey:KenaikanPangkatID" json:"-"`
	Riwayat    []KenaikanPangkatRiwayat `gorm:"foreignKey:KenaikanPangkatID" json:"-"`

	Timestamp
}

func (KenaikanPangkat) TableName() string { return "kenaikan_pangkat" }

// Syarat mengembalikan persyaratan yang berlaku untuk pengajuan ini.
func (k KenaikanPangkat) Syarat() []KPSyarat {
	if len(k.Persyaratan) == 0 {
		return KPSyaratBawaan
	}
	return k.Persyaratan
}

func (k *KenaikanPangkat) BeforeCreate(_ *gorm.DB) error {
	if k.ID == uuid.Nil {
		k.ID = uuid.New()
	}
	return nil
}

type KenaikanPangkatBerkas struct {
	ID                uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	KenaikanPangkatID uuid.UUID `gorm:"type:uuid;not null;index" json:"kenaikan_pangkat_id"`
	BerkasPersyaratan
	Timestamp

	KenaikanPangkat *KenaikanPangkat `gorm:"foreignKey:KenaikanPangkatID;constraint:OnDelete:CASCADE" json:"-"`
	Dokumen         *Dokumen         `gorm:"foreignKey:DokumenID" json:"-"`
}

func (KenaikanPangkatBerkas) TableName() string { return "kenaikan_pangkat_berkas" }

func (b *KenaikanPangkatBerkas) BeforeCreate(_ *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return nil
}

type KenaikanPangkatRiwayat struct {
	ID                uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	KenaikanPangkatID uuid.UUID `gorm:"type:uuid;not null;index" json:"kenaikan_pangkat_id"`
	DariStatus        string    `gorm:"type:varchar(30)" json:"dari_status"`
	KeStatus          string    `gorm:"type:varchar(30);not null" json:"ke_status"`
	Oleh              uuid.UUID `gorm:"type:uuid;not null" json:"oleh"`
	Catatan           string    `gorm:"type:text" json:"catatan"`
	CreatedAt         time.Time `gorm:"type:timestamp with time zone" json:"created_at"`

	KenaikanPangkat *KenaikanPangkat `gorm:"foreignKey:KenaikanPangkatID;constraint:OnDelete:CASCADE" json:"-"`
	Pengguna        *User            `gorm:"foreignKey:Oleh" json:"-"`
}

func (KenaikanPangkatRiwayat) TableName() string { return "kenaikan_pangkat_riwayat" }

func (r *KenaikanPangkatRiwayat) BeforeCreate(_ *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}
