// Package arsipkan dipakai modul lain untuk memasukkan dokumen final ke arsip
// kepegawaian guru secara otomatis (tampil sebagai "Sistem · modul X").
package arsipkan

import (
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Data struct {
	PendidikID     uuid.UUID
	SekolahID      uuid.UUID
	Kategori       string // entities.ArsipKategori*
	JenisDokumen   string
	Nomor          string
	TanggalDokumen *time.Time
	Keterangan     string
	DokumenID      uuid.UUID
	SumberModul    string // mis. "cuti"
	SumberID       uuid.UUID
	Oleh           uuid.UUID // akun yang memfinalkan dokumen
}

// Otomatis menulis arsip versi 1 beserta log unggah. Panggil di transaksi yang sama
// dengan langkah final modul supaya arsip dan status selalu konsisten.
func Otomatis(tx *gorm.DB, d Data) error {
	sumber := d.SumberID
	a := entities.Arsip{
		PendidikID: d.PendidikID, SekolahID: d.SekolahID, Kategori: d.Kategori,
		JenisDokumen: d.JenisDokumen, Nomor: d.Nomor, TanggalDokumen: d.TanggalDokumen,
		Keterangan: d.Keterangan, VersiTerkini: 1, SumberModul: d.SumberModul, SumberID: &sumber,
	}
	if err := tx.Omit("Pendidik", "Sekolah", "Versi").Create(&a).Error; err != nil {
		return err
	}
	if err := tx.Omit("Dokumen", "LampiranDokumen", "Pengunggah").Create(&entities.ArsipVersi{
		ArsipID: a.ID, Versi: 1, DokumenID: d.DokumenID, DiunggahOleh: d.Oleh, Catatan: "Diarsipkan otomatis",
	}).Error; err != nil {
		return err
	}
	return tx.Omit("Arsip", "User").Create(&entities.ArsipLog{
		ArsipID: a.ID, Versi: 1, Aksi: entities.ArsipAksiMengunggah, UserID: d.Oleh, Keterangan: "otomatis dari modul " + d.SumberModul,
	}).Error
}

// IkutPindah memindahkan arsip pendidik (beserta berkas semua versinya) ke sekolahnya
// sekarang, supaya arsip mengikuti guru saat pindah sekolah: sekolah baru bisa membuka,
// sekolah lama tidak lagi. Panggil di transaksi yang sama dengan perubahan sekolah_id
// pendidik. Tidak melakukan apa-apa bila arsipnya sudah di sekolah itu.
func IkutPindah(tx *gorm.DB, pendidikID, sekolahID uuid.UUID) error {
	pindah := tx.Model(&entities.Arsip{}).Where("pendidik_id = ? AND sekolah_id <> ?", pendidikID, sekolahID)
	var ids []uuid.UUID
	if err := pindah.Session(&gorm.Session{}).Pluck("id", &ids).Error; err != nil || len(ids) == 0 {
		return err
	}
	if err := tx.Model(&entities.Dokumen{}).
		Where("sekolah_id IS NOT NULL AND (id IN (?) OR id IN (?))",
			tx.Model(&entities.ArsipVersi{}).Select("dokumen_id").Where("arsip_id IN ?", ids),
			tx.Model(&entities.ArsipVersi{}).Select("lampiran_dokumen_id").Where("arsip_id IN ? AND lampiran_dokumen_id IS NOT NULL", ids)).
		Update("sekolah_id", sekolahID).Error; err != nil {
		return err
	}
	return tx.Model(&entities.Arsip{}).Where("id IN ?", ids).Update("sekolah_id", sekolahID).Error
}
