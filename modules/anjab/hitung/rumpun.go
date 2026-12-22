package hitung

import "strings"

const rumpunAgama = "pendidikan agama dan budi pekerti"

// padanan menyamakan singkatan dan nama lama dengan nama mapel di Permendikdasmen 13/2025.
var padanan = map[string]string{
	"pai": rumpunAgama, "agama": rumpunAgama, "paibp": rumpunAgama, "pabp": rumpunAgama,
	"ppkn": "pendidikan pancasila", "pkn": "pendidikan pancasila",
	"pendidikan pancasila dan kewarganegaraan": "pendidikan pancasila",
	"ipa":         "ilmu pengetahuan alam",
	"ips":         "ilmu pengetahuan sosial",
	"mtk":         "matematika",
	"pjok":        "pendidikan jasmani olahraga dan kesehatan",
	"penjas":      "pendidikan jasmani olahraga dan kesehatan",
	"penjaskes":   "pendidikan jasmani olahraga dan kesehatan",
	"penjasorkes": "pendidikan jasmani olahraga dan kesehatan",
	"tik":         "informatika",
	"seni budaya": "seni budaya dan prakarya", "seni dan budaya": "seni budaya dan prakarya",
	"seni musik": "seni budaya dan prakarya", "seni rupa": "seni budaya dan prakarya",
	"seni teater": "seni budaya dan prakarya", "seni tari": "seni budaya dan prakarya",
	"sbdp": "seni budaya dan prakarya", "prakarya": "seni budaya dan prakarya",
	"prakarya budi daya": "seni budaya dan prakarya", "prakarya kerajinan": "seni budaya dan prakarya",
	"prakarya rekayasa": "seni budaya dan prakarya", "prakarya pengolahan": "seni budaya dan prakarya",
	"pkwu": "prakarya dan kewirausahaan", "sejarah indonesia": "sejarah",
	"kka":  "koding dan kecerdasan artifisial",
	"ipas": "projek ilmu pengetahuan alam dan sosial", "projek ipas": "projek ilmu pengetahuan alam dan sosial",
}

var tandaBaca = strings.NewReplacer(",", " ", ".", " ", "(", " ", ")", " ", "&", " dan ", "/", " ")

// KunciRumpun menyamakan mapel yang diampu guru yang sama walau ditulis berbeda: singkatan
// ("IPA"), agama tertentu, jenis seni/prakarya, dan versi "Tingkat Lanjut".
func KunciRumpun(s string) string {
	k := strings.TrimSuffix(KunciMapel(tandaBaca.Replace(s)), " tingkat lanjut")
	if strings.HasPrefix(k, "pendidikan agama") {
		return rumpunAgama
	}
	if p, ok := padanan[k]; ok {
		return p
	}
	return k
}
