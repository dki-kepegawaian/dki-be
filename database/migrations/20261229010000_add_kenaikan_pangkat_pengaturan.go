package migrations

import (
	"github.com/Caknoooo/go-gin-clean-starter/database"
	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"gorm.io/gorm"
)

func init() {
	database.RegisterMigration("20261229010000_add_kenaikan_pangkat_pengaturan", Up20261229010000AddKenaikanPangkatPengaturan, Down20261229010000AddKenaikanPangkatPengaturan)
}

func Up20261229010000AddKenaikanPangkatPengaturan(db *gorm.DB) error {
	return db.AutoMigrate(&entities.KenaikanPangkatPengaturan{}, &entities.KenaikanPangkat{})
}

func Down20261229010000AddKenaikanPangkatPengaturan(db *gorm.DB) error {
	for _, k := range []string{"persyaratan", "isian"} {
		if err := db.Migrator().DropColumn(&entities.KenaikanPangkat{}, k); err != nil {
			return err
		}
	}
	return db.Migrator().DropTable(&entities.KenaikanPangkatPengaturan{})
}
