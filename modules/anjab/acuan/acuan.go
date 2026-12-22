// Package acuan memuat struktur kurikulum SD–SMK dari Lampiran II Permendikdasmen No. 13 Tahun 2025
// (Tabel 1–13) sebagai JP per rombel per minggu.
package acuan

const Peraturan = "Permendikdasmen No. 13 Tahun 2025"

// Dasar JP yang dipakai satu periode.
const (
	DasarIntrakurikuler = "intrakurikuler"
	DasarTotal          = "total" // intrakurikuler + kokurikuler
)

type Beban struct {
	Jenjang string  `json:"jenjang"`
	Mapel   string  `json:"mapel"`
	Tingkat int     `json:"tingkat"`
	Intra   float64 `json:"jp_intrakurikuler"`
	Total   float64 `json:"jp_total"`
	Pilihan bool    `json:"pilihan"` // dihitung per kelompok belajar, bukan per rombel
}

type baris struct {
	mapel        string
	intra, total float64
}

const (
	agama     = "Pendidikan Agama dan Budi Pekerti"
	pancasila = "Pendidikan Pancasila"
	indonesia = "Bahasa Indonesia"
	mtk       = "Matematika"
	inggris   = "Bahasa Inggris"
	pjok      = "Pendidikan Jasmani, Olahraga, dan Kesehatan"
	info      = "Informatika"
	seni      = "Seni dan Budaya"
	seniPra   = "Seni, Budaya, dan Prakarya"
	koding    = "Koding dan Kecerdasan Artifisial"
)

// Daftar menyusun tabel acuan. JP per minggu = JP per tahun dibagi asumsi minggu di tabel (36, atau 32 di kelas akhir).
//
//   - SD: mapel yang diampu guru kelas tidak dicantumkan karena kebutuhan guru kelas = jumlah rombel.
//   - SMA kelas X: IPA (6/9 JP) dan IPS (8/12 JP) dibagi rata ke mapel penyusunnya, sesuai pilihan
//     pengorganisasian paralel, supaya cocok dengan mapel di SK guru.
//   - SMK kelas XII: program 3 tahun. PKL tidak dicantumkan karena berlangsung di dunia kerja.
//   - Muatan lokal tidak dicantumkan: peraturan hanya memberi batas paling banyak 2 JP.
func Daftar() []Beban {
	var out []Beban
	isi := func(jenjang string, tingkat []int, pilihan bool, rows ...baris) {
		for _, r := range rows {
			for _, t := range tingkat {
				out = append(out, Beban{jenjang, r.mapel, t, r.intra, r.total, pilihan})
			}
		}
	}

	isi("SD", []int{1, 2, 3, 4, 5, 6}, false, baris{agama, 3, 4}, baris{pjok, 3, 4})
	isi("SD", []int{3, 4, 5, 6}, false, baris{inggris, 2, 2})
	isi("SD", []int{5, 6}, true, baris{koding, 2, 2})

	isi("SMP", []int{7, 8, 9}, false,
		baris{agama, 2, 3}, baris{pancasila, 2, 3}, baris{indonesia, 5, 6}, baris{mtk, 4, 5},
		baris{"Ilmu Pengetahuan Alam", 4, 5}, baris{"Ilmu Pengetahuan Sosial", 3, 4},
		baris{inggris, 3, 4}, baris{pjok, 2, 3}, baris{info, 2, 3}, baris{seniPra, 2, 3})
	isi("SMP", []int{7, 8, 9}, true, baris{koding, 2, 2})

	isi("SMA", []int{10}, false,
		baris{agama, 2, 3}, baris{pancasila, 2, 2}, baris{indonesia, 3, 4}, baris{mtk, 3, 4},
		baris{"Fisika", 2, 3}, baris{"Kimia", 2, 3}, baris{"Biologi", 2, 3},
		baris{"Sosiologi", 2, 3}, baris{"Ekonomi", 2, 3}, baris{"Sejarah", 2, 3}, baris{"Geografi", 2, 3},
		baris{inggris, 3, 3}, baris{pjok, 2, 3}, baris{info, 2, 2}, baris{seniPra, 2, 2})
	isi("SMA", []int{10}, true, baris{koding, 2, 2})
	isi("SMA", []int{11, 12}, false,
		baris{agama, 2, 3}, baris{pancasila, 2, 2}, baris{indonesia, 3, 4}, baris{mtk, 3, 4},
		baris{inggris, 3, 3}, baris{pjok, 2, 3}, baris{"Sejarah", 2, 2}, baris{seni, 2, 2})
	for _, m := range []string{
		"Matematika Tingkat Lanjut", "Fisika", "Kimia", "Biologi", "Geografi", "Sejarah Tingkat Lanjut",
		"Sosiologi", "Ekonomi", "Bahasa Indonesia Tingkat Lanjut", "Bahasa Inggris Tingkat Lanjut",
		"Bahasa Arab", "Bahasa Jepang", "Bahasa Jerman", "Bahasa Korea", "Bahasa Mandarin", "Bahasa Prancis",
		"Antropologi", info, koding,
	} {
		isi("SMA", []int{11, 12}, true, baris{m, 5, 5})
	}
	isi("SMA", []int{11, 12}, true, baris{"Prakarya dan Kewirausahaan", 2, 2})

	isi("SMK", []int{10}, false,
		baris{agama, 3, 3}, baris{pancasila, 2, 2}, baris{indonesia, 3, 4}, baris{pjok, 3, 3},
		baris{"Sejarah", 2, 2}, baris{seni, 2, 2}, baris{mtk, 3, 4}, baris{inggris, 3, 4}, baris{info, 3, 4},
		baris{"Projek Ilmu Pengetahuan Alam dan Sosial", 5, 6}, baris{"Dasar-Dasar Program Keahlian", 12, 12})
	isi("SMK", []int{10}, true, baris{koding, 2, 2})
	isi("SMK", []int{11}, false,
		baris{agama, 2.5, 3}, baris{pancasila, 1.5, 2}, baris{indonesia, 2.5, 3}, baris{pjok, 1.5, 2},
		baris{"Sejarah", 1.5, 2}, baris{mtk, 2.5, 3}, baris{inggris, 3, 4},
		baris{"Konsentrasi Keahlian", 18, 18}, baris{"Kreativitas, Inovasi, dan Kewirausahaan", 5, 5})
	isi("SMK", []int{11}, true, baris{"Mata Pelajaran Pilihan", 4, 4})
	isi("SMK", []int{12}, false,
		baris{agama, 1, 1.5}, baris{pancasila, 1, 1}, baris{indonesia, 1, 1.5},
		baris{mtk, 1.5, 1.5}, baris{inggris, 2, 2},
		baris{"Konsentrasi Keahlian", 11, 11}, baris{"Kreativitas, Inovasi, dan Kewirausahaan", 2.5, 2.5})
	isi("SMK", []int{12}, true, baris{"Mata Pelajaran Pilihan", 2, 2})
	return out
}
