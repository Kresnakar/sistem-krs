package krs

// MODUL ANGGOTA 6 (ITA) - keputusan dosen wali: setujui/tolak satu atau banyak
// KRS dan permintaan perubahan sekaligus (F-KRS-13, F-UBH-04), dengan validasi
// ulang sebelum persetujuan (F-KRS-14), penguncian detail KRS saat disetujui
// (F-KRS-12), log audit (F-AUD-01) dan notifikasi mahasiswa (F-NTF-01).
//
// Endpoint lama (setujui/tolak satu per satu) pada krs.approval.handler.go
// tidak diubah. File ini menambah jalur "keputusan" yang lebih lengkap.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
)

const (
	AksiSetujui = "setujui"
	AksiTolak   = "tolak"

	// Batas jumlah item per permintaan massal agar satu request tidak terlalu berat.
	MaksKeputusanMassal = 100
)

var ErrPermintaanKeputusanTidakValid = errors.New("permintaan keputusan tidak valid")

// HasilKeputusan hasil per item; satu item gagal tidak menggagalkan item lain.
type HasilKeputusan struct {
	ID          int           `json:"id"`
	Berhasil    bool          `json:"berhasil"`
	Pesan       string        `json:"pesan"`
	Pelanggaran []Pelanggaran `json:"pelanggaran,omitempty"`
}

func normalisasiKeputusan(ids []int, aksi, catatan string) ([]int, string, error) {
	aksi = strings.ToLower(strings.TrimSpace(aksi))
	if aksi != AksiSetujui && aksi != AksiTolak {
		return nil, "", fmt.Errorf("%w: aksi harus 'setujui' atau 'tolak'", ErrPermintaanKeputusanTidakValid)
	}
	catatan = strings.TrimSpace(catatan)
	if aksi == AksiTolak && catatan == "" {
		return nil, "", fmt.Errorf("%w: catatan penolakan wajib diisi", ErrPermintaanKeputusanTidakValid)
	}
	if len(ids) == 0 {
		return nil, "", fmt.Errorf("%w: pilih minimal satu data", ErrPermintaanKeputusanTidakValid)
	}
	if len(ids) > MaksKeputusanMassal {
		return nil, "", fmt.Errorf("%w: maksimal %d data per permintaan", ErrPermintaanKeputusanTidakValid, MaksKeputusanMassal)
	}

	seen := map[int]bool{}
	unik := make([]int, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, "", fmt.Errorf("%w: id tidak valid", ErrPermintaanKeputusanTidakValid)
		}
		if !seen[id] {
			seen[id] = true
			unik = append(unik, id)
		}
	}
	return unik, aksi, nil
}

// KeputusanKRS memproses banyak KRS sekaligus. ip dipakai untuk log audit.
func (s *Service) KeputusanKRS(ctx context.Context, dosenWaliID int, ids []int, aksi, catatan, ip string) ([]HasilKeputusan, error) {
	ids, aksi, err := normalisasiKeputusan(ids, aksi, catatan)
	if err != nil {
		return nil, err
	}
	catatan = strings.TrimSpace(catatan)

	hasil := make([]HasilKeputusan, 0, len(ids))
	for _, id := range ids {
		hasil = append(hasil, s.keputusanSatuKRS(ctx, dosenWaliID, id, aksi, catatan, ip))
	}
	return hasil, nil
}

func (s *Service) keputusanSatuKRS(ctx context.Context, dosenWaliID, krsID int, aksi, catatan, ip string) HasilKeputusan {
	gagal := func(pesan string) HasilKeputusan {
		return HasilKeputusan{ID: krsID, Pesan: pesan}
	}

	tx, err := s.repo.db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("keputusan KRS %d: %v", krsID, err)
		return gagal("terjadi kesalahan pada server")
	}
	defer tx.Rollback()

	// Kunci baris KRS agar mahasiswa tidak bisa menarik/mengubahnya selama diputuskan.
	var nim, status string
	err = tx.QueryRowContext(ctx, `
		SELECT k.nim, k.status
		FROM krs k
		JOIN mahasiswa m ON m.nim = k.nim
		WHERE k.id = ? AND (k.dosen_wali_id = ? OR m.dosen_wali_id = ?)
		FOR UPDATE`, krsID, dosenWaliID, dosenWaliID).Scan(&nim, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return gagal("KRS tidak ditemukan atau bukan bimbingan Anda")
	}
	if err != nil {
		log.Printf("keputusan KRS %d: %v", krsID, err)
		return gagal("terjadi kesalahan pada server")
	}
	if status != "Diajukan" {
		return gagal("status KRS harus Diajukan (saat ini: " + status + ")")
	}

	if aksi == AksiTolak {
		if _, err := tx.ExecContext(ctx, `
			UPDATE krs
			SET status = 'Ditolak', catatan_penolakan = ?, disetujui_pada = NULL
			WHERE id = ?`, catatan, krsID); err != nil {
			log.Printf("keputusan KRS %d: %v", krsID, err)
			return gagal("terjadi kesalahan pada server")
		}
		if err := tulisAuditDanNotif(ctx, tx, dosenWaliID, nim, ip, auditKeputusan{
			Aktivitas: "Menolak KRS", Tabel: "krs", IDData: krsID,
			Sebelum: map[string]any{"status": "Diajukan"},
			Sesudah: map[string]any{"status": "Ditolak", "catatan": catatan},
			Judul:   "KRS ditolak dosen wali",
			Pesan:   "KRS Anda ditolak. Catatan dosen wali: " + catatan,
			Jenis:   "Penolakan",
		}); err != nil {
			log.Printf("keputusan KRS %d: %v", krsID, err)
			return gagal("terjadi kesalahan pada server")
		}
		if err := tx.Commit(); err != nil {
			log.Printf("keputusan KRS %d: %v", krsID, err)
			return gagal("terjadi kesalahan pada server")
		}
		return HasilKeputusan{ID: krsID, Berhasil: true, Pesan: "KRS ditolak"}
	}

	// --- setujui: validasi ulang tepat sebelum persetujuan (F-KRS-14)
	k, err := s.repo.GetKRSByID(ctx, krsID)
	if err != nil {
		log.Printf("keputusan KRS %d: %v", krsID, err)
		return gagal("terjadi kesalahan pada server")
	}
	pelanggaran, _, _, err := s.periksaKRS(ctx, k)
	if err != nil {
		log.Printf("keputusan KRS %d: %v", krsID, err)
		return gagal("terjadi kesalahan pada server")
	}
	if len(pelanggaran) > 0 {
		return HasilKeputusan{
			ID:          krsID,
			Pesan:       fmt.Sprintf("Persetujuan diblokir: ditemukan %d pelanggaran pada validasi ulang", len(pelanggaran)),
			Pelanggaran: pelanggaran,
		}
	}

	// Total SKS disinkronkan dari kelas yang benar-benar terdaftar.
	var total int
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(mk.sks), 0)
		FROM krs_detail kd
		JOIN kelas kl ON kl.id = kd.kelas_id
		JOIN mata_kuliah mk ON mk.kode_mk = kl.kode_mk
		WHERE kd.krs_id = ? AND kd.status = 'Terdaftar'`, krsID).Scan(&total); err != nil {
		log.Printf("keputusan KRS %d: %v", krsID, err)
		return gagal("terjadi kesalahan pada server")
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE krs
		SET status = 'Disetujui', disetujui_pada = NOW(),
		    catatan_penolakan = NULL, total_sks = ?
		WHERE id = ?`, total, krsID); err != nil {
		log.Printf("keputusan KRS %d: %v", krsID, err)
		return gagal("terjadi kesalahan pada server")
	}
	// Penguncian: seluruh kelas pada KRS menjadi final.
	if _, err := tx.ExecContext(ctx, `
		UPDATE krs_detail SET status_persetujuan = 'Final'
		WHERE krs_id = ? AND status = 'Terdaftar'`, krsID); err != nil {
		log.Printf("keputusan KRS %d: %v", krsID, err)
		return gagal("terjadi kesalahan pada server")
	}
	if err := tulisAuditDanNotif(ctx, tx, dosenWaliID, nim, ip, auditKeputusan{
		Aktivitas: "Menyetujui KRS", Tabel: "krs", IDData: krsID,
		Sebelum: map[string]any{"status": "Diajukan"},
		Sesudah: map[string]any{"status": "Disetujui", "total_sks": total},
		Judul:   "KRS disetujui dosen wali",
		Pesan:   "KRS Anda telah disetujui dan dikunci. Perubahan hanya dapat diajukan pada masa perubahan KRS.",
		Jenis:   "Persetujuan",
	}); err != nil {
		log.Printf("keputusan KRS %d: %v", krsID, err)
		return gagal("terjadi kesalahan pada server")
	}
	if err := tx.Commit(); err != nil {
		log.Printf("keputusan KRS %d: %v", krsID, err)
		return gagal("terjadi kesalahan pada server")
	}
	return HasilKeputusan{ID: krsID, Berhasil: true, Pesan: "KRS disetujui dan dikunci"}
}

// KeputusanPerubahan memproses banyak permintaan perubahan KRS sekaligus.
// Penerapan perubahan ke krs_detail memakai Repository.SetujuiPermintaan yang sudah ada
// (transaksional, kuota dicek dengan FOR UPDATE).
func (s *Service) KeputusanPerubahan(ctx context.Context, dosenWaliID int, ids []int, aksi, catatan, ip string) ([]HasilKeputusan, error) {
	ids, aksi, err := normalisasiKeputusan(ids, aksi, catatan)
	if err != nil {
		return nil, err
	}
	catatan = strings.TrimSpace(catatan)

	hasil := make([]HasilKeputusan, 0, len(ids))
	for _, id := range ids {
		hasil = append(hasil, s.keputusanSatuPerubahan(ctx, dosenWaliID, id, aksi, catatan, ip))
	}
	return hasil, nil
}

func (s *Service) keputusanSatuPerubahan(ctx context.Context, dosenWaliID, id int, aksi, catatan, ip string) HasilKeputusan {
	gagal := func(pesan string) HasilKeputusan {
		return HasilKeputusan{ID: id, Pesan: pesan}
	}

	pre, err := s.repo.GetPermintaan(ctx, id)
	if errors.Is(err, ErrPermintaanNotFound) {
		return gagal("permintaan tidak ditemukan atau bukan bimbingan Anda")
	}
	if err != nil {
		log.Printf("keputusan perubahan %d: %v", id, err)
		return gagal("terjadi kesalahan pada server")
	}

	// Kepemilikan: KRS harus bimbingan dosen ini. Pesan sengaja sama dengan "tidak ditemukan".
	k, err := s.repo.GetKRSForDosen(ctx, pre.KRSID, dosenWaliID)
	if errors.Is(err, ErrKRSNotFound) {
		return gagal("permintaan tidak ditemukan atau bukan bimbingan Anda")
	}
	if err != nil {
		log.Printf("keputusan perubahan %d: %v", id, err)
		return gagal("terjadi kesalahan pada server")
	}
	if pre.Status != "Menunggu" {
		return gagal("permintaan sudah diproses (" + pre.Status + ")")
	}
	if k.Status != "Disetujui" {
		return gagal("perubahan hanya berlaku untuk KRS berstatus Disetujui (saat ini: " + k.Status + ")")
	}

	var judul, pesan, jenis, aktivitas, statusBaru string
	if aksi == AksiSetujui {
		if err := s.repo.SetujuiPermintaan(ctx, id, dosenWaliID); err != nil {
			// Pesan bisnis (kuota penuh, SKS melebihi batas, dst) diteruskan apa adanya.
			if errors.Is(err, ErrPermintaanNotFound) || errors.Is(err, ErrPermintaanDiproses) || isPesanBisnis(err) {
				return gagal(err.Error())
			}
			log.Printf("keputusan perubahan %d: %v", id, err)
			return gagal("terjadi kesalahan pada server")
		}
		judul, jenis, aktivitas, statusBaru = "Perubahan KRS disetujui", "Persetujuan", "Menyetujui Perubahan KRS", "Disetujui"
		pesan = fmt.Sprintf("Permintaan perubahan KRS (%s) telah disetujui dosen wali.", pre.JenisPerubahan)
	} else {
		if err := s.repo.TolakPermintaan(ctx, id, dosenWaliID, catatan); err != nil {
			return gagal(err.Error())
		}
		judul, jenis, aktivitas, statusBaru = "Perubahan KRS ditolak", "Penolakan", "Menolak Perubahan KRS", "Ditolak"
		pesan = fmt.Sprintf("Permintaan perubahan KRS (%s) ditolak. Catatan dosen wali: %s", pre.JenisPerubahan, catatan)
	}

	// Audit + notifikasi dicatat setelah keputusan berhasil; kegagalannya tidak membatalkan keputusan.
	if tx, err := s.repo.db.BeginTx(ctx, nil); err == nil {
		defer tx.Rollback()
		if err := tulisAuditDanNotif(ctx, tx, dosenWaliID, pre.NIM, ip, auditKeputusan{
			Aktivitas: aktivitas, Tabel: "permintaan_perubahan", IDData: id,
			Sebelum: map[string]any{"status": "Menunggu"},
			Sesudah: map[string]any{"status": statusBaru, "jenis": pre.JenisPerubahan, "catatan": catatan},
			Judul:   judul, Pesan: pesan, Jenis: jenis,
		}); err != nil {
			log.Printf("audit/notifikasi perubahan %d: %v", id, err)
		} else if err := tx.Commit(); err != nil {
			log.Printf("audit/notifikasi perubahan %d: %v", id, err)
		}
	}

	if aksi == AksiSetujui {
		return HasilKeputusan{ID: id, Berhasil: true, Pesan: "perubahan KRS disetujui dan diterapkan"}
	}
	return HasilKeputusan{ID: id, Berhasil: true, Pesan: "perubahan KRS ditolak"}
}

// isPesanBisnis: repository mengembalikan error biasa untuk pelanggaran aturan
// (mis. "kuota kelas 3 sudah penuh"). Error teknis database tidak boleh bocor ke pengguna.
func isPesanBisnis(err error) bool {
	msg := err.Error()
	for _, awalan := range []string{"kuota kelas", "total SKS", "kelas ", "permintaan perubahan tidak memiliki", "permintaan tidak ditemukan"} {
		if strings.HasPrefix(msg, awalan) {
			return true
		}
	}
	return false
}

// ------------------------------------------------------------ audit + notifikasi

type auditKeputusan struct {
	Aktivitas string
	Tabel     string
	IDData    int
	Sebelum   map[string]any
	Sesudah   map[string]any
	Judul     string
	Pesan     string
	Jenis     string // Persetujuan atau Penolakan
}

func tulisAuditDanNotif(ctx context.Context, tx *sql.Tx, dosenWaliID int, nim, ip string, a auditKeputusan) error {
	sebelum, _ := json.Marshal(a.Sebelum)
	sesudah, _ := json.Marshal(a.Sesudah)

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO log_audit
		    (aktor_tipe, aktor_id, aktivitas, nama_tabel, id_data,
		     data_sebelum, data_sesudah, ip_address)
		VALUES ('Dosen Wali', ?, ?, ?, ?, ?, ?, ?)`,
		strconv.Itoa(dosenWaliID), a.Aktivitas, a.Tabel, strconv.Itoa(a.IDData),
		string(sebelum), string(sesudah), potongIP(ip)); err != nil {
		return fmt.Errorf("gagal mencatat log audit: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO notifikasi (penerima_tipe, penerima_id, judul, pesan, jenis)
		VALUES ('Mahasiswa', ?, ?, ?, ?)`, nim, a.Judul, a.Pesan, a.Jenis); err != nil {
		return fmt.Errorf("gagal membuat notifikasi: %w", err)
	}
	return nil
}

func potongIP(ip string) any {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return nil
	}
	if len(ip) > 45 {
		ip = ip[:45]
	}
	return ip
}
