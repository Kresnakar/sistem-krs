package rekap

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Hasil ekspor siap dikirim ke browser.
type Hasil struct {
	ContentType string
	NamaFile    string
	Data        []byte
}

// Eksport mengubah Tabel menjadi berkas sesuai format: csv, xlsx, atau pdf (F-REK-04).
// Tidak memakai pustaka luar, sehingga go.mod/go.sum anggota lain tidak berubah.
func Eksport(format string, t *Tabel) (*Hasil, error) {
	base := namaBerkas(t.Judul)

	switch strings.ToLower(format) {
	case "csv":
		data, err := buatCSV(t)
		if err != nil {
			return nil, err
		}
		return &Hasil{"text/csv; charset=utf-8", base + ".csv", data}, nil
	case "xlsx":
		data, err := buatXLSX(t)
		if err != nil {
			return nil, err
		}
		return &Hasil{
			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
			base + ".xlsx", data,
		}, nil
	case "pdf":
		data, err := buatPDF(t)
		if err != nil {
			return nil, err
		}
		return &Hasil{"application/pdf", base + ".pdf", data}, nil
	}
	return nil, fmt.Errorf("format ekspor tidak dikenal: %q (gunakan csv, xlsx, atau pdf)", format)
}

// teks mengubah nilai sel menjadi teks tampilan.
func teks(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		return fmt.Sprintf("%.2f", x)
	default:
		return fmt.Sprint(x)
	}
}

var bukanSlug = regexp.MustCompile(`[^a-z0-9]+`)

// namaBerkas membuat nama berkas aman: huruf kecil, tanda hubung, plus tanggal.
func namaBerkas(judul string) string {
	slug := strings.Trim(bukanSlug.ReplaceAllString(strings.ToLower(judul), "-"), "-")
	if slug == "" {
		slug = "rekap"
	}
	if len(slug) > 80 {
		slug = strings.Trim(slug[:80], "-")
	}
	return slug + "-" + time.Now().Format("20060102")
}
