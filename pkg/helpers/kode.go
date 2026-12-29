package helpers

import (
	"fmt"
	"regexp"
	"strings"
)

var bukanKode = regexp.MustCompile(`[^a-z0-9]+`)

// KodeDari membuat kode huruf kecil bergaris bawah dari nama, maksimal maks karakter,
// ditambah _2, _3, ... selama kode itu sudah dipakai.
func KodeDari(nama string, maks int, dipakai func(string) bool) string {
	dasar := strings.Trim(bukanKode.ReplaceAllString(strings.ToLower(nama), "_"), "_")
	if dasar == "" {
		dasar = "lainnya"
	}
	for i := 1; ; i++ {
		akhir := ""
		if i > 1 {
			akhir = fmt.Sprintf("_%d", i)
		}
		k := dasar[:min(len(dasar), maks-len(akhir))] + akhir
		if !dipakai(k) {
			return k
		}
	}
}
