package rekap

import (
	"bytes"
	"encoding/csv"
)

// buatCSV menulis CSV berawalan BOM UTF-8 agar Excel membaca karakter dengan benar.
func buatCSV(t *Tabel) ([]byte, error) {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	w := csv.NewWriter(&buf)
	if err := w.Write(t.Kolom); err != nil {
		return nil, err
	}
	for _, baris := range t.Baris {
		rec := make([]string, len(baris))
		for i, v := range baris {
			// Angka (termasuk negatif) dibiarkan apa adanya; hanya teks yang diamankan.
			if str, ok := v.(string); ok {
				rec[i] = amankanRumus(str)
			} else {
				rec[i] = teks(v)
			}
		}
		if err := w.Write(rec); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// amankanRumus mencegah CSV injection: sel yang diawali = + - @ akan dibaca
// Excel sebagai rumus, jadi diberi tanda petik di depannya.
func amankanRumus(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}
