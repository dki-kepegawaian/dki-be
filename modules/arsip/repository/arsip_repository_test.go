package repository

import (
	"testing"
	"time"
)

func TestAwalHariMemakaiWIB(t *testing.T) {
	got, err := awalHari("2026-12-22")
	if err != nil {
		t.Fatal(err)
	}
	if mau := time.Date(2026, 12, 21, 17, 0, 0, 0, time.UTC); !got.Equal(mau) {
		t.Errorf("awalHari = %v, mau %v", got.UTC(), mau)
	}
	if _, err := awalHari(""); err == nil {
		t.Error("tanggal kosong harus galat supaya saringan dilewati")
	}
}
