package dto

import (
	"mime/multipart"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
)

type (
	// LogbookRequest membuat atau mengubah catatan satu hari (multipart). Saat mengubah,
	// bukti kosong berarti bukti lama dipertahankan.
	LogbookRequest struct {
		Tanggal   string                `form:"tanggal" binding:"required,datetime=2006-01-02"`
		Kehadiran string                `form:"kehadiran" binding:"required,oneof=hadir izin cuti sakit libur"`
		Uraian    string                `form:"uraian" binding:"max=2000"`
		Capaian   string                `form:"capaian" binding:"max=1000"`
		Bukti     *multipart.FileHeader `form:"bukti"`
	}

	LogbookBuatRequest struct {
		PendidikID string `form:"pendidik_id" binding:"required,uuid"`
		LogbookRequest
	}

	// LogbookAjukanRequest mengirim semua draf seorang pegawai pada satu bulan ke Sudin.
	LogbookAjukanRequest struct {
		PendidikID string `json:"pendidik_id" binding:"required,uuid"`
		Bulan      string `json:"bulan" binding:"required,datetime=2006-01"`
	}

	// LogbookSetujuiRequest: nilai wajib untuk hari hadir, diabaikan untuk hari tidak aktif.
	LogbookSetujuiRequest struct {
		Nilai *int `json:"nilai" binding:"omitempty,min=1,max=5"`
	}

	LogbookKembalikanRequest struct {
		Catatan string `json:"catatan" binding:"required,max=1000"`
	}

	LogbookResponse struct {
		ID          string          `json:"id"`
		Tanggal     string          `json:"tanggal"`
		Kehadiran   string          `json:"kehadiran"`
		Uraian      string          `json:"uraian"`
		Capaian     string          `json:"capaian"`
		Status      string          `json:"status"`
		Bukti       *DokumenRingkas `json:"bukti"`
		Nilai       *int            `json:"nilai"`
		Catatan     string          `json:"catatan"`
		DiperiksaAt *time.Time      `json:"diperiksa_at"`
		UpdatedAt   time.Time       `json:"updated_at"`
	}

	// LogbookBulanResponse adalah logbook seorang pegawai pada satu bulan.
	LogbookBulanResponse struct {
		Pendidik *PendidikRingkas  `json:"pendidik"`
		Sekolah  *SekolahRingkas   `json:"sekolah"`
		Entri    []LogbookResponse `json:"entri"`
	}

	// LogbookHitungan adalah rekap satu pegawai pada satu bulan. RataNilai hanya menghitung
	// catatan terverifikasi yang bernilai; null bila belum ada.
	LogbookHitungan struct {
		Hadir          int64    `json:"hadir"`
		Izin           int64    `json:"izin"`
		Cuti           int64    `json:"cuti"`
		Sakit          int64    `json:"sakit"`
		Libur          int64    `json:"libur"`
		Draf           int64    `json:"draf"`
		Diajukan       int64    `json:"diajukan"`
		PerluPerbaikan int64    `json:"perlu_perbaikan"`
		Terverifikasi  int64    `json:"terverifikasi"`
		RataNilai      *float64 `json:"rata_nilai"`
	}

	LogbookRekapResponse struct {
		Pendidik PendidikRingkas `json:"pendidik"`
		Sekolah  *SekolahRingkas `json:"sekolah"`
		LogbookHitungan
	}
)

func FromLogbook(l entities.KinerjaLogbook) LogbookResponse {
	return LogbookResponse{
		ID: l.ID.String(), Tanggal: l.Tanggal.Format("2006-01-02"), Kehadiran: l.Kehadiran,
		Uraian: l.Uraian, Capaian: l.Capaian, Status: l.Status, Bukti: dokumen(l.Bukti),
		Nilai: l.Nilai, Catatan: l.Catatan, DiperiksaAt: l.DiperiksaAt, UpdatedAt: l.UpdatedAt,
	}
}

func FromLogbookBulan(p entities.Pendidik, items []entities.KinerjaLogbook) LogbookBulanResponse {
	r := LogbookBulanResponse{Pendidik: pendidik(&p), Sekolah: sekolah(p.Sekolah), Entri: make([]LogbookResponse, 0, len(items))}
	for _, l := range items {
		r.Entri = append(r.Entri, FromLogbook(l))
	}
	return r
}

func FromLogbookRekap(p entities.Pendidik, h LogbookHitungan) LogbookRekapResponse {
	return LogbookRekapResponse{Pendidik: *pendidik(&p), Sekolah: sekolah(p.Sekolah), LogbookHitungan: h}
}
