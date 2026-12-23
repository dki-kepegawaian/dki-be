package migrations

import (
	"github.com/Caknoooo/go-gin-clean-starter/database"
	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/helpers"
	"gorm.io/gorm"
)

func init() {
	database.RegisterMigration("20261223010000_add_cuti_surat_dokter", Up20261223010000AddCutiSuratDokter, Down20261223010000AddCutiSuratDokter)
}

func Up20261223010000AddCutiSuratDokter(db *gorm.DB) error {
	if err := db.AutoMigrate(&entities.Cuti{}); err != nil {
		return err
	}
	// Pengajuan lama ikut dihitung ulang tanpa hari libur supaya kuotanya kembali.
	var items []entities.Cuti
	if err := db.Select("id", "tanggal_mulai", "tanggal_selesai", "hari_kerja").Find(&items).Error; err != nil {
		return err
	}
	for _, c := range items {
		if n := helpers.HariKerja(c.TanggalMulai, c.TanggalSelesai); n != c.HariKerja {
			if err := db.Model(&entities.Cuti{}).Where("id = ?", c.ID).UpdateColumn("hari_kerja", n).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func Down20261223010000AddCutiSuratDokter(db *gorm.DB) error {
	return db.Migrator().DropColumn(&entities.Cuti{}, "surat_dokter_id")
}
