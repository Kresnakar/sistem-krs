package rekap

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Handler melayani endpoint rekap. Seluruh endpoint bersifat GET (hanya baca).
// Pembatasan peran (Admin Prodi dan Kaprodi) dipasang di cmd/server/main.go.
type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/rekap/opsi", h.Opsi)
	mux.HandleFunc("GET /api/rekap/kelas", h.Kelas)
	mux.HandleFunc("GET /api/rekap/kelas/{id}/peserta", h.Peserta)
	mux.HandleFunc("GET /api/rekap/kelas/{id}/daftar-tunggu", h.DaftarTunggu)
	mux.HandleFunc("GET /api/rekap/permintaan", h.Permintaan)
	mux.HandleFunc("GET /api/rekap/status-krs", h.StatusKRS)
}

func tulisJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func tulisError(w http.ResponseWriter, status int, pesan string) {
	tulisJSON(w, status, map[string]string{"error": pesan})
}

// tanganiError memetakan error layanan ke kode HTTP. Error tak terduga dicatat
// di log server dan tidak dibocorkan ke pengguna.
func tanganiError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrKelasNotFound), errors.Is(err, ErrSemesterNotFound):
		tulisError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrFilterTidakValid):
		tulisError(w, http.StatusBadRequest, err.Error())
	default:
		log.Printf("rekap: %v", err)
		tulisError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
	}
}

// intQuery membaca parameter angka; kosong dianggap 0, tidak valid -> error.
func intQuery(r *http.Request, nama string) (int, error) {
	v := strings.TrimSpace(r.URL.Query().Get(nama))
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, errors.New("parameter " + nama + " tidak valid")
	}
	return n, nil
}

// kirimTabel: JSON bila tidak ada ?format=, selain itu berkas unduhan.
func kirimTabel(w http.ResponseWriter, r *http.Request, t *Tabel) {
	format := strings.TrimSpace(r.URL.Query().Get("format"))
	if format == "" {
		tulisJSON(w, http.StatusOK, t)
		return
	}

	hasil, err := Eksport(format, t)
	if err != nil {
		tulisError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", hasil.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+hasil.NamaFile+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(hasil.Data)
}

func (h *Handler) Opsi(w http.ResponseWriter, r *http.Request) {
	semesterID, err := intQuery(r, "semester_id")
	if err != nil {
		tulisError(w, http.StatusBadRequest, err.Error())
		return
	}
	data, err := h.service.Opsi(r.Context(), semesterID)
	if err != nil {
		tanganiError(w, err)
		return
	}
	tulisJSON(w, http.StatusOK, data)
}

func (h *Handler) Kelas(w http.ResponseWriter, r *http.Request) {
	semesterID, err := intQuery(r, "semester_id")
	if err != nil {
		tulisError(w, http.StatusBadRequest, err.Error())
		return
	}
	q := r.URL.Query()
	t, err := h.service.TabelKelas(r.Context(), FilterKelas{
		SemesterID:   semesterID,
		KodeMK:       strings.TrimSpace(q.Get("kode_mk")),
		Kurikulum:    strings.TrimSpace(q.Get("kurikulum")),
		Dosen:        strings.TrimSpace(q.Get("dosen")),
		Ketersediaan: strings.ToLower(strings.TrimSpace(q.Get("status"))),
	})
	if err != nil {
		tanganiError(w, err)
		return
	}
	kirimTabel(w, r, t)
}

func (h *Handler) Peserta(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		tulisError(w, http.StatusBadRequest, "id kelas tidak valid")
		return
	}
	t, err := h.service.TabelPeserta(r.Context(), id)
	if err != nil {
		tanganiError(w, err)
		return
	}
	kirimTabel(w, r, t)
}

func (h *Handler) DaftarTunggu(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		tulisError(w, http.StatusBadRequest, "id kelas tidak valid")
		return
	}
	semua := r.URL.Query().Get("semua") == "1"
	t, err := h.service.TabelDaftarTunggu(r.Context(), id, semua)
	if err != nil {
		tanganiError(w, err)
		return
	}
	kirimTabel(w, r, t)
}

func (h *Handler) Permintaan(w http.ResponseWriter, r *http.Request) {
	semesterID, err := intQuery(r, "semester_id")
	if err != nil {
		tulisError(w, http.StatusBadRequest, err.Error())
		return
	}
	t, err := h.service.TabelPermintaan(r.Context(), semesterID)
	if err != nil {
		tanganiError(w, err)
		return
	}
	kirimTabel(w, r, t)
}

func (h *Handler) StatusKRS(w http.ResponseWriter, r *http.Request) {
	semesterID, err := intQuery(r, "semester_id")
	if err != nil {
		tulisError(w, http.StatusBadRequest, err.Error())
		return
	}
	dosenWaliID, err := intQuery(r, "dosen_wali_id")
	if err != nil {
		tulisError(w, http.StatusBadRequest, err.Error())
		return
	}
	t, err := h.service.TabelStatusKRS(r.Context(), semesterID, dosenWaliID, r.URL.Query().Get("status"))
	if err != nil {
		tanganiError(w, err)
		return
	}
	kirimTabel(w, r, t)
}
