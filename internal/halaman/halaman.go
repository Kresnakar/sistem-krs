package halaman

import (
	"bytes"
	"encoding/json"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
)

type Data struct {
	Judul string

	// Daftar data dinamis halaman (dipopulate handler sebelum render).
	MataKuliah []map[string]any
	Kesetaraan []map[string]any
	Semester   []map[string]any
	Periode    []map[string]any

	// Data halaman mahasiswa (F3): KRS dan kelas aktif.
	KRS   map[string]any
	Kelas []map[string]any

	// Daftar KRS bimbingan untuk halaman dosen wali (F4).
	DaftarKRS []map[string]any
}

// Halaman menyimpan template yang sudah ter-parse dan menyediakan handler
// untuk merender halaman tersebut dengan data yang diberikan.
type Halaman struct {
	tmpl *template.Template
}

// Muat memuat template dari direktori; nama file tanpa ekstensi, misal. "login"
// akan memuat file "templates/login.html".
func Muat(dir, nama string) (*Halaman, error) {
	tmpl := template.New(nama).Funcs(template.FuncMap{
		"toJson": func(v any) template.JS {
			b, err := json.Marshal(v)
			if err != nil {
				return template.JS("null")
			}
			return template.JS(string(b))
		},
	})
	src, err := os.ReadFile(filepath.Join(dir, nama+".html"))
	if err != nil {
		return nil, err
	}
	if _, err := tmpl.Parse(string(src)); err != nil {
		return nil, err
	}
	return &Halaman{tmpl: tmpl}, nil
}

// Render merender template <nama> dengan data ke ResponseWriter.
func (h *Halaman) Render(w http.ResponseWriter, r *http.Request, nama string, data Data) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	var buf bytes.Buffer
	if err := h.tmpl.Execute(&buf, data); err != nil {
		return err
	}
	_, _ = w.Write(buf.Bytes())
	return nil
}

// Handler mengembalikan http.Handler yang merender template <nama> dengan data.
func (h *Halaman) Handler(nama string, data Data) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h.Render(w, r, nama, data); err != nil {
			http.Error(w, "Gagal menampilkan halaman", http.StatusInternalServerError)
		}
	}
}
