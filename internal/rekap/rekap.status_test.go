package rekap

import (
	"database/sql"
	"testing"
	"time"
)

func TestStatusEfektifKedaluwarsa(t *testing.T) {
	sekarang := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	lalu := sql.NullTime{Time: sekarang.Add(-time.Hour), Valid: true}
	depan := sql.NullTime{Time: sekarang.Add(time.Hour), Valid: true}
	kosong := sql.NullTime{}

	cases := []struct {
		nama, status     string
		selesaiKRS, ubah sql.NullTime
		want             string
	}{
		{"draft setelah masa pengisian", "Draft", lalu, depan, "Kedaluwarsa"},
		{"draft saat masa pengisian", "Draft", depan, depan, "Draft"},
		{"diajukan sebelum perubahan berakhir", "Diajukan", lalu, depan, "Diajukan"},
		{"diajukan setelah perubahan berakhir", "Diajukan", lalu, lalu, "Kedaluwarsa"},
		{"disetujui tidak berubah", "Disetujui", lalu, lalu, "Disetujui"},
		{"ditolak tidak berubah", "Ditolak", lalu, lalu, "Ditolak"},
		{"belum mengisi tidak berubah", "Belum Mengisi", lalu, lalu, "Belum Mengisi"},
		{"periode belum diatur", "Draft", kosong, kosong, "Draft"},
	}
	for _, c := range cases {
		if got := StatusEfektif(c.status, c.selesaiKRS, c.ubah, sekarang); got != c.want {
			t.Errorf("%s: dapat %q, seharusnya %q", c.nama, got, c.want)
		}
	}
}
