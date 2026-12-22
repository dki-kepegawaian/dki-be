package migrations

import (
	"github.com/Caknoooo/go-gin-clean-starter/database"
	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"gorm.io/gorm"
)

func init() {
	database.RegisterMigration("20261222000000_add_pensiun_status_nikah", Up20261222000000AddPensiunStatusNikah, Down20261222000000AddPensiunStatusNikah)
}

// Menambah status_nikah ke pensiun; pengajuan lama terisi 'menikah'.
func Up20261222000000AddPensiunStatusNikah(db *gorm.DB) error {
	return db.AutoMigrate(&entities.Pensiun{})
}

func Down20261222000000AddPensiunStatusNikah(db *gorm.DB) error {
	return db.Migrator().DropColumn(&entities.Pensiun{}, "status_nikah")
}
