package migrations

import (
	"github.com/Caknoooo/go-gin-clean-starter/database"
	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"gorm.io/gorm"
)

func init() {
	database.RegisterMigration("20261223000000_create_kinerja_logbook_table", Up20261223000000CreateKinerjaLogbookTable, Down20261223000000CreateKinerjaLogbookTable)
}

func Up20261223000000CreateKinerjaLogbookTable(db *gorm.DB) error {
	return db.AutoMigrate(&entities.KinerjaLogbook{})
}

func Down20261223000000CreateKinerjaLogbookTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&entities.KinerjaLogbook{})
}
