package migrations

import (
	"github.com/Caknoooo/go-gin-clean-starter/database"
	"gorm.io/gorm"
)

func init() {
	database.RegisterMigration("20261224000000_add_arsip_versi_dokumen_index", Up20261224000000AddArsipVersiDokumenIndex, Down20261224000000AddArsipVersiDokumenIndex)
}

// Setiap dokumen yang dibuka dicari di arsip_versi untuk mencatat aksesnya (CatatAksesArsip).
func Up20261224000000AddArsipVersiDokumenIndex(db *gorm.DB) error {
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_arsip_versi_dokumen_id ON arsip_versi (dokumen_id)").Error; err != nil {
		return err
	}
	return db.Exec("CREATE INDEX IF NOT EXISTS idx_arsip_versi_lampiran_dokumen_id ON arsip_versi (lampiran_dokumen_id)").Error
}

func Down20261224000000AddArsipVersiDokumenIndex(db *gorm.DB) error {
	return db.Exec("DROP INDEX IF EXISTS idx_arsip_versi_dokumen_id, idx_arsip_versi_lampiran_dokumen_id").Error
}
