package krs

// MODUL ANGGOTA 6 (ITA) - endpoint tambahan untuk dosen wali.
//
//	GET  /api/krs/dosen/krs/{krs_id}/validasi   laporan validasi ulang + riwayat nilai + IPS + status kunci
//	POST /api/krs/dosen/keputusan/krs           setujui/tolak banyak KRS   {"ids":[..],"aksi":"setujui|tolak","catatan":".."}
//	POST /api/krs/dosen/keputusan/perubahan     setujui/tolak banyak permintaan perubahan (bentuk body sama)

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"

	"github.com/gorilla/sessions"
)

type DosenKeputusanHandler struct {
	service *Service
	store   *sessions.CookieStore
}

func NewDosenKeputusanHandler(service *Service, store *sessions.CookieStore) *DosenKeputusanHandler {
	return &DosenKeputusanHandler{service: service, store: store}
}

func (h *DosenKeputusanHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/krs/dosen/krs/{krs_id}/validasi", h.Validasi)
	mux.HandleFunc("POST /api/krs/dosen/keputusan/krs", h.KeputusanKRS)
	mux.HandleFunc("POST /api/krs/dosen/keputusan/perubahan", h.KeputusanPerubahan)
}

type keputusanRequest struct {
	IDs     []int  `json:"ids"`
	Aksi    string `json:"aksi"`
	Catatan string `json:"catatan"`
}

type keputusanResponse struct {
	Hasil    []HasilKeputusan `json:"hasil"`
	Berhasil int              `json:"berhasil"`
	Gagal    int              `json:"gagal"`
}

func alamatIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (h *DosenKeputusanHandler) Validasi(w http.ResponseWriter, r *http.Request) {
	dosenID, ok := sessionDosenWaliID(r, h.store)
	if !ok {
		writeError(w, http.StatusUnauthorized, "session dosen wali tidak valid")
		return
	}
	krsID, err := parsePathID(r, "krs_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "KRS id tidak valid")
		return
	}

	laporan, err := h.service.LaporanValidasiKRS(r.Context(), krsID, dosenID)
	if errors.Is(err, ErrKRSNotFound) {
		writeError(w, http.StatusNotFound, "KRS tidak ditemukan atau bukan bimbingan Anda")
		return
	}
	if err != nil {
		log.Printf("validasi KRS %d: %v", krsID, err)
		writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
		return
	}
	writeJSON(w, http.StatusOK, laporan)
}

func (h *DosenKeputusanHandler) KeputusanKRS(w http.ResponseWriter, r *http.Request) {
	h.keputusan(w, r, h.service.KeputusanKRS)
}

func (h *DosenKeputusanHandler) KeputusanPerubahan(w http.ResponseWriter, r *http.Request) {
	h.keputusan(w, r, h.service.KeputusanPerubahan)
}

type fungsiKeputusan func(ctx context.Context, dosenWaliID int, ids []int, aksi, catatan, ip string) ([]HasilKeputusan, error)

func (h *DosenKeputusanHandler) keputusan(w http.ResponseWriter, r *http.Request, proses fungsiKeputusan) {
	dosenID, ok := sessionDosenWaliID(r, h.store)
	if !ok {
		writeError(w, http.StatusUnauthorized, "session dosen wali tidak valid")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req keputusanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	hasil, err := proses(r.Context(), dosenID, req.IDs, req.Aksi, req.Catatan, alamatIP(r))
	if errors.Is(err, ErrPermintaanKeputusanTidakValid) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		log.Printf("keputusan: %v", err)
		writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
		return
	}

	resp := keputusanResponse{Hasil: hasil}
	for _, item := range hasil {
		if item.Berhasil {
			resp.Berhasil++
		} else {
			resp.Gagal++
		}
	}
	writeJSON(w, http.StatusOK, resp)
}
