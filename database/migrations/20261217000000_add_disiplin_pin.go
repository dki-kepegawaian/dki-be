package migrations

import (
	"github.com/Caknoooo/go-gin-clean-starter/database"
	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"gorm.io/gorm"
)

func init() {
	database.RegisterMigration("20261217000000_add_disiplin_pin", Up20261217000000AddDisiplinPin, Down20261217000000AddDisiplinPin)
}

// Menambah akses PIN per kasus disiplin (pin_hash, pin_gagal, pin_terkunci_sampai).
func Up20261217000000AddDisiplinPin(db *gorm.DB) error {
	return db.AutoMigrate(&entities.Disiplin{})
}

func Down20261217000000AddDisiplinPin(db *gorm.DB) error {
	for _, c := range []string{"pin_hash", "pin_gagal", "pin_terkunci_sampai"} {
		if err := db.Migrator().DropColumn(&entities.Disiplin{}, c); err != nil {
			return err
		}
	}
	return nil
}
