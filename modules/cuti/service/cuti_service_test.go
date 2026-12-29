package service

import (
	"mime/multipart"
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/modules/cuti/dto"
)

func TestCekKeputusan(t *testing.T) {
	lengkap := dto.KeputusanRequest{
		Keputusan: entities.CutiStatusDisetujui, NomorSuratIzin: "800/1",
		TanggalSuratIzin: "2026-12-22", SuratIzin: &multipart.FileHeader{},
	}
	tanpaPindaian := lengkap
	tanpaPindaian.SuratIzin = nil
	for nama, k := range map[string]struct {
		req dto.KeputusanRequest
		ok  bool
	}{
		"disetujui lengkap":        {lengkap, true},
		"disetujui tanpa pindaian": {tanpaPindaian, false},
		"ditolak dengan alasan":    {dto.KeputusanRequest{Keputusan: entities.CutiStatusDitolak, Catatan: "Formasi kurang"}, true},
		"ditolak tanpa alasan":     {dto.KeputusanRequest{Keputusan: entities.CutiStatusDitolak, Catatan: "  "}, false},
	} {
		if err := cekKeputusan(k.req); (err == nil) != k.ok {
			t.Errorf("%s: err = %v", nama, err)
		}
	}
}

func TestAturanCuti(t *testing.T) {
	for status, mau := range map[string]bool{
		entities.StatusKepegawaianKKI: true, entities.StatusKepegawaianPPPKPW: true,
		entities.StatusKepegawaianPNS: false, entities.StatusKepegawaianPPPK: false,
	} {
		if bolehCuti(status) != mau {
			t.Errorf("bolehCuti(%s) = %v, mau %v", status, !mau, mau)
		}
	}
	for jenis := range labelJenis {
		if mau := jenis != entities.CutiJenisSakit; perluNotaDinas(jenis) != mau {
			t.Errorf("perluNotaDinas(%s) = %v, mau %v", jenis, !mau, mau)
		}
	}
}
