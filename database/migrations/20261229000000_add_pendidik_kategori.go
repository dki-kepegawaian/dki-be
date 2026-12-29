package migrations

import (
	"github.com/Caknoooo/go-gin-clean-starter/database"
	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"gorm.io/gorm"
)

func init() {
	database.RegisterMigration("20261229000000_add_pendidik_kategori", Up20261229000000AddPendidikKategori, Down20261229000000AddPendidikKategori)
}

func Up20261229000000AddPendidikKategori(db *gorm.DB) error {
	return db.AutoMigrate(&entities.Pendidik{})
}

func Down20261229000000AddPendidikKategori(db *gorm.DB) error {
	return db.Migrator().DropColumn(&entities.Pendidik{}, "kategori")
}
