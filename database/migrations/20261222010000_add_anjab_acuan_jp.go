package migrations

import (
	"github.com/Caknoooo/go-gin-clean-starter/database"
	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"gorm.io/gorm"
)

func init() {
	database.RegisterMigration("20261222010000_add_anjab_acuan_jp", Up20261222010000AddAnjabAcuanJP, Down20261222010000AddAnjabAcuanJP)
}

// JP boleh pecahan (SMK), penanda mapel pilihan, dasar JP periode, dan kelompok belajar per sekolah.
func Up20261222010000AddAnjabAcuanJP(db *gorm.DB) error {
	if err := db.Exec("ALTER TABLE anjab_beban ALTER COLUMN jp TYPE numeric(5,2)").Error; err != nil {
		return err
	}
	return db.AutoMigrate(&entities.AnjabPeriode{}, &entities.AnjabBeban{}, &entities.AnjabKelompok{})
}

// Turun membulatkan JP pecahan ke atas karena kolom lama hanya menerima bilangan bulat.
func Down20261222010000AddAnjabAcuanJP(db *gorm.DB) error {
	if err := db.Migrator().DropTable(&entities.AnjabKelompok{}); err != nil {
		return err
	}
	if err := db.Migrator().DropColumn(&entities.AnjabBeban{}, "pilihan"); err != nil {
		return err
	}
	if err := db.Migrator().DropColumn(&entities.AnjabPeriode{}, "dasar_jp"); err != nil {
		return err
	}
	return db.Exec("ALTER TABLE anjab_beban ALTER COLUMN jp TYPE bigint USING ceil(jp)::bigint").Error
}
