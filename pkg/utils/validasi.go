package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func init() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}
	// Pesan memakai nama kolom JSON/form, bukan nama field Go.
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		for _, tag := range []string{"json", "form"} {
			if n := strings.Split(f.Tag.Get(tag), ",")[0]; n != "" && n != "-" {
				return n
			}
		}
		return f.Name
	})
}

// Isian adalah satu kolom (nama JSON) yang melanggar aturan binding.
type Isian struct{ Kolom, Pesan string }

// GalatIsian mengurai galat validator per kolom; kosong bila err bukan galat validasi.
func GalatIsian(err error) []Isian {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return nil
	}
	out := make([]Isian, 0, len(ve))
	for _, e := range ve {
		out = append(out, Isian{e.Field(), aturan(e)})
	}
	return out
}

// ErrValidasi mengubah galat ShouldBind menjadi 400 dengan pesan berbahasa Indonesia.
func ErrValidasi(err error) error {
	if daftar := GalatIsian(err); len(daftar) > 0 {
		pesan := make([]string, 0, len(daftar))
		for _, g := range daftar {
			pesan = append(pesan, strings.ReplaceAll(g.Kolom, "_", " ")+" "+g.Pesan)
		}
		return ErrBadRequest(strings.Join(pesan, "; "))
	}
	var te *json.UnmarshalTypeError
	if errors.As(err, &te) && te.Field != "" {
		return ErrBadRequest(strings.ReplaceAll(te.Field, "_", " ") + " tidak sesuai format")
	}
	return ErrBadRequest("format data tidak valid")
}

func aturan(e validator.FieldError) string {
	satuan := ""
	switch e.Kind() {
	case reflect.String:
		satuan = " karakter"
	case reflect.Slice, reflect.Array, reflect.Map:
		satuan = " isian"
	}
	switch e.Tag() {
	case "required", "required_if", "required_without", "required_with":
		return "wajib diisi"
	case "max", "lte":
		return "maksimal " + ribuan(e.Param()) + satuan
	case "min", "gte":
		return "minimal " + ribuan(e.Param()) + satuan
	case "len":
		return "harus " + e.Param() + satuan
	case "numeric", "number":
		return "harus berupa angka"
	case "email":
		return "bukan alamat email yang benar"
	case "uuid":
		return "tidak valid"
	case "datetime":
		return "bukan tanggal yang benar"
	case "oneof":
		return "harus salah satu dari: " + strings.Join(strings.Fields(e.Param()), ", ")
	}
	return "tidak valid"
}

// ribuan memberi titik pada bilangan bulat: 1000 menjadi 1.000.
func ribuan(s string) string {
	for i := len(s) - 3; i > 0; i -= 3 {
		s = fmt.Sprintf("%s.%s", s[:i], s[i:])
	}
	return s
}
