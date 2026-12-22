package utils

import (
	"testing"

	"github.com/gin-gonic/gin/binding"
)

func TestErrValidasi(t *testing.T) {
	var req struct {
		NamaGuru string `json:"nama_guru" binding:"required"`
		Alasan   string `json:"alasan" binding:"max=1000"`
	}
	req.Alasan = string(make([]byte, 1001))
	got := ErrValidasi(binding.Validator.ValidateStruct(&req)).Error()
	if want := "nama guru wajib diisi; alasan maksimal 1.000 karakter"; got != want {
		t.Fatalf("pesan = %q, ingin %q", got, want)
	}
}
