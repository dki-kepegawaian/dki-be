package dto

type (
	TambahRequest struct {
		Name string `json:"name" binding:"required,min=2,max=100"`
		// Username: 3-50 karakter huruf kecil, angka, titik, garis bawah (mis. bimo.rajendra). Opsional.
		Username   string `json:"username" binding:"omitempty,min=3,max=50"`
		NIP        string `json:"nip" binding:"omitempty,numeric,len=18"`
		Email      string `json:"email" binding:"required,email,max=255"`
		TelpNumber string `json:"telp_number" binding:"omitempty,max=20"`
		Role       string `json:"role" binding:"required,oneof=staf_sudin operator_sekolah pimpinan admin"`
		// SekolahID wajib untuk operator_sekolah.
		SekolahID string `json:"sekolah_id" binding:"omitempty,uuid"`
		// SudinID untuk staf_sudin/pimpinan. Staf Sudin selalu memakai Sudin-nya sendiri; admin boleh mengisi, kosong = Sudin Jakarta Barat.
		SudinID  string `json:"sudin_id" binding:"omitempty,uuid"`
		Password string `json:"password" binding:"required,min=8,max=72"`
	}

	UbahRequest struct {
		Name string `json:"name" binding:"required,min=2,max=100"`
		// Username: 3-50 karakter huruf kecil, angka, titik, garis bawah (mis. bimo.rajendra). Opsional.
		Username   string `json:"username" binding:"omitempty,min=3,max=50"`
		NIP        string `json:"nip" binding:"omitempty,numeric,len=18"`
		Email      string `json:"email" binding:"required,email,max=255"`
		TelpNumber string `json:"telp_number" binding:"omitempty,max=20"`
		Role       string `json:"role" binding:"required,oneof=staf_sudin operator_sekolah pimpinan admin"`
		SekolahID  string `json:"sekolah_id" binding:"omitempty,uuid"`
		SudinID    string `json:"sudin_id" binding:"omitempty,uuid"`
		IsAktif    *bool  `json:"is_aktif" binding:"required"`
	}

	ResetPasswordRequest struct {
		PasswordBaru string `json:"password_baru" binding:"required,min=8,max=72"`
	}

	// AkunBaru memuat password awal; hanya dikirim sekali, saat akun dibuat.
	AkunBaru struct {
		NPSN      string `json:"npsn"`
		Sekolah   string `json:"sekolah"`
		Kecamatan string `json:"kecamatan"`
		Username  string `json:"username"`
		Password  string `json:"password"`
	}

	Filter struct {
		Search    string
		Role      string
		SekolahID string
		Aktif     *bool
		Offset    int
		Limit     int
	}
)
