package rekap_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kresnakar/sistem-krs/internal/halaman"
)

// Memastikan templates/rekap.html dapat dimuat paket halaman milik tim dan
// dirender lengkap (judul dari data, tidak ada sintaks template tersisa).
func TestHalamanRekapDirender(t *testing.T) {
	h, err := halaman.Muat("../../templates", "rekap")
	if err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	h.Handler("rekap", halaman.Data{Judul: "Rekap Uji"})(rec, httptest.NewRequest("GET", "/rekap", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}

	body := rec.Body.String()
	for _, s := range []string{"<title>Rekap Uji</title>", "Rekap Peserta Kelas", `action="/logout"`,
		"/api/rekap/kelas", "classList.add('embed')"} {
		if !strings.Contains(body, s) {
			t.Errorf("tidak memuat %q", s)
		}
	}
	if strings.Contains(body, "{{") {
		t.Error("masih ada sintaks template yang belum diproses")
	}
}
