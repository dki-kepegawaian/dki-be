package dto

import (
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
)

func TestFromEntityMenyamarkanNIK(t *testing.T) {
	const nik = "3173050101900008"
	tiket := entities.DapodikTiket{Isian: map[string]string{"nik_operator_baru": nik, "nama_operator_baru": "Rizky"}}
	r := FromEntity(tiket, false)
	if got := r.Isian["nik_operator_baru"]; got != "3173 05•• •••• 0008" {
		t.Errorf("NIK tersamar = %q", got)
	}
	if r.Isian["nama_operator_baru"] != "Rizky" {
		t.Error("isian lain tidak boleh berubah")
	}
	if got := FromEntity(tiket, true).Isian["nik_operator_baru"]; got != nik {
		t.Errorf("NIK utuh = %q", got)
	}
}
