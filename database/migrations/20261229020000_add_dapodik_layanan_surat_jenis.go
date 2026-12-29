package migrations

import (
	"github.com/Caknoooo/go-gin-clean-starter/database"
	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func init() {
	database.RegisterMigration("20261229020000_add_dapodik_layanan_surat_jenis", Up20261229020000AddDapodikLayananSuratJenis, Down20261229020000AddDapodikLayananSuratJenis)
}

func Up20261229020000AddDapodikLayananSuratJenis(db *gorm.DB) error {
	if err := db.AutoMigrate(&entities.DapodikLayanan{}, &entities.SuratJenis{}, &entities.Surat{}, &entities.SuratPendidik{}); err != nil {
		return err
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&[]entities.DapodikLayanan{
		{Kode: entities.DapodikJenisRevisiAkunOperator, Label: "Pergantian/revisi akun operator", Deskripsi: "Ganti atau perbaiki akun operator.", Urutan: 1, Aktif: true},
		{Kode: entities.DapodikJenisAutentikasiPTK, Label: "Autentikasi PTK/Admin Dapodik", Deskripsi: "Reset autentikasi akun PTK/admin.", Urutan: 2, Aktif: true},
		{Kode: entities.DapodikJenisKodeReferral, Label: "Kode referral operator yayasan", Deskripsi: "Minta kode referral operator yayasan.", Urutan: 3, Aktif: true},
		{Kode: entities.DapodikJenisPerbaikanDataPTK, Label: "Perbaikan data PTK", Deskripsi: "Koreksi data PTK yang terkunci.", Urutan: 4, Aktif: true},
		{Kode: entities.DapodikJenisLainnya, Label: "Lainnya", Deskripsi: "Permintaan lain terkait Dapodik.", Urutan: 1000, Aktif: true},
	}).Error; err != nil {
		return err
	}
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&entities.SuratJenis{
		Kode: "surat_tugas", Label: "Surat tugas", Deskripsi: "Penugasan satu atau beberapa guru untuk satu kegiatan.",
		Judul:      "SURAT TUGAS",
		Pembuka:    "Yang bertanda tangan di bawah ini, {penanda_tangan}, memberikan tugas kepada:",
		Penutup:    "Demikian surat tugas ini dibuat untuk dilaksanakan dengan penuh tanggung jawab.",
		BanyakGuru: true, Aktif: true,
	}).Error
}

func Down20261229020000AddDapodikLayananSuratJenis(db *gorm.DB) error {
	return db.Migrator().DropTable(&entities.SuratPendidik{}, &entities.SuratJenis{}, &entities.DapodikLayanan{})
}
