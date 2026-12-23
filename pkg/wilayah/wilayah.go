// Package wilayah berisi daftar kecamatan per Sudin.
package wilayah

// Kecamatan memakai kode Sudin sebagai kunci. Kepulauan Seribu dilayani dalam Sudin tersendiri dan belum ada di sini.
var Kecamatan = map[string][]string{
	"JB": {"Cengkareng", "Grogol Petamburan", "Kalideres", "Kebon Jeruk", "Kembangan", "Palmerah", "Taman Sari", "Tambora"},
	"JP": {"Cempaka Putih", "Gambir", "Johar Baru", "Kemayoran", "Menteng", "Sawah Besar", "Senen", "Tanah Abang"},
	"JS": {"Cilandak", "Jagakarsa", "Kebayoran Baru", "Kebayoran Lama", "Mampang Prapatan", "Pancoran", "Pasar Minggu", "Pesanggrahan", "Setiabudi", "Tebet"},
	"JT": {"Cakung", "Cipayung", "Ciracas", "Duren Sawit", "Jatinegara", "Kramat Jati", "Makasar", "Matraman", "Pasar Rebo", "Pulo Gadung"},
	"JU": {"Cilincing", "Kelapa Gading", "Koja", "Pademangan", "Penjaringan", "Tanjung Priok"},
}
