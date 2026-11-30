package prasyarat

type Prasaratan struct {
	ID           int     `json:"id"`
	KodeMK       string  `json:"kode_mk"`
	KodeMKSyarat *string `json:"kode_mk_syarat,omitempty"`
	NilaiMinimal *string `json:"nilai_minimal,omitempty"`
}

type PrasaratanHasil struct {
	KodeMKSyarat string `json:"kode_mk_syarat,omitempty"`
	NilaiMinimal string `json:"nilai_minimal,omitempty"`
	Terpenuhi    bool   `json:"terpenuhi"`
	Keterangan   string `json:"keterangan"`
}

type HasilEvaluasiPrasyarat struct {
	NIM       string              `json:"nim"`
	KodeMK    string              `json:"kode_mk"`
	Memenuhi  bool                `json:"memenuhi"`
	Ringkasan string              `json:"ringkasan"`
	Detail    []PrasaratanHasil   `json:"detail,omitempty"`
}
