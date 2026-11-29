package halaman

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMuatDanHandler(t *testing.T) {
	cases := []struct {
		nama  string
		judul string
	}{
		{"login", "Login - Sistem KRS"},
		{"index", "Sistem KRS - Modul Kurikulum & Prasyarat"},
		{"mahasiswa", "Dashboard Mahasiswa — Sistem KRS"},
		{"dosen", "Dashboard Dosen Wali — Sistem KRS"},
	}

	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			h, err := Muat("../../templates", tc.nama)
			if err != nil {
				t.Fatalf("gagal memuat template: %v", err)
			}

			rec := httptest.NewRecorder()
			h.Handler(tc.nama, Data{Judul: tc.judul})(rec, httptest.NewRequest(http.MethodGet, "/"+tc.nama, nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("status code = %d, ingin %d", rec.Code, http.StatusOK)
			}
			if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
				t.Fatalf("content-type = %q, ingin %q", got, "text/html; charset=utf-8")
			}
			if !strings.Contains(rec.Body.String(), "<!DOCTYPE html>") {
				t.Fatalf("body tidak berisi doctype html: %q", rec.Body.String())
			}

			expected := tc.judul
			if esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(tc.judul); esc != tc.judul {
				expected = esc
			}
			if !strings.Contains(rec.Body.String(), "<title>"+expected+"</title>") {
				t.Fatalf("body tidak memuat judul yang diharapkan: %q", rec.Body.String())
			}
		})
	}
}
