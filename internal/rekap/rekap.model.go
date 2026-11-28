// Paket rekap: rekap peserta kelas, daftar tunggu, permintaan kelas, status KRS,
// beserta ekspor CSV/XLSX/PDF.
//
// MODUL ANGGOTA 6 (ITA) - Persetujuan dan Rekap.
// Seluruh file di paket ini milik modul Ita dan bersifat hanya-baca terhadap
// tabel milik anggota lain (kelas, krs, krs_detail, daftar_tunggu, dst).
package rekap

// Tabel adalah bentuk umum hasil rekap. Satu bentuk ini dipakai untuk tampilan
// web (JSON) sekaligus untuk ekspor CSV/XLSX/PDF, sehingga isi keduanya
// selalu identik.
type Tabel struct {
	Judul string         `json:"judul"`
	Kolom []string       `json:"kolom"`
	Baris [][]any        `json:"baris"`
	Meta  map[string]any `json:"meta,omitempty"`
}

// SemesterInfo ringkasan semester untuk filter dan judul laporan.
type SemesterInfo struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
	Aktif bool   `json:"aktif"`
}

// FilterKelas adalah filter rekap per kelas (F-REK-03).
type FilterKelas struct {
	SemesterID   int
	KodeMK       string
	Kurikulum    string
	Dosen        string
	Ketersediaan string // "", "penuh", atau "tersedia"
}

// KelasRekap satu baris rekap per kelas (F-REK-01).
type KelasRekap struct {
	ID           int
	KodeMK       string
	NamaMK       string
	Kurikulum    string
	SKS          int
	KodeParalel  string
	Dosen        string
	Jadwal       string
	Kuota        int
	Peserta      int
	Terisi       int // nilai kolom kelas.terisi (penghitung yang dipakai pendaftaran KRS)
	Ditahan      int // kursi hasil promosi daftar tunggu yang menunggu konfirmasi
	Antrean      int // mahasiswa yang masih mengantre
	Sisa         int // kuota - peserta - ditahan (tidak kurang dari 0)
	StatusKelas  string
	Ketersediaan string // "Penuh" atau "Tersedia"
}

// PesertaRekap satu peserta kelas (F-REK-02).
type PesertaRekap struct {
	NIM       string
	Nama      string
	Angkatan  int
	StatusKRS string
}

// AntreanRekap satu baris daftar tunggu (F-REK-02).
type AntreanRekap struct {
	NIM             string
	Nama            string
	WaktuDaftar     string
	Status          string
	AlasanDilewati  string
	BatasKonfirmasi string
}

// StatusKRSRekap status KRS satu mahasiswa (F-REK-07).
type StatusKRSRekap struct {
	NIM       string
	Nama      string
	Angkatan  int
	DosenWali string
	Status    string
	TotalSKS  int
	BatasSKS  int
	Diajukan  string
	Disetujui string
}
