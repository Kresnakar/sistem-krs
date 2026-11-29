package rekap

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"time"
)

var (
	ErrKelasNotFound    = errors.New("kelas tidak ditemukan")
	ErrSemesterNotFound = errors.New("semester tidak ditemukan")
)

// Repository hanya MEMBACA data. Tidak ada INSERT/UPDATE/DELETE di paket ini.
type Repository struct {
	db *sql.DB

	skemaOnce sync.Once
	skema     skemaInfo
}

// skemaInfo mencatat kolom opsional milik modul Daftar Tunggu (Sholeh).
// Kolom ini dipakai kode daftar tunggu, tetapi belum ada di migrations/001.
// Dengan deteksi ini rekap tetap jalan di kedua kondisi skema.
type skemaInfo struct {
	alasanDilewati       bool
	batasKonfirmasi      bool
	daftarTungguIDDetail bool
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) deteksiSkema() skemaInfo {
	r.skemaOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		rows, err := r.db.QueryContext(ctx, `
			SELECT TABLE_NAME, COLUMN_NAME
			FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE()
			  AND (
			        (TABLE_NAME = 'daftar_tunggu'
			         AND COLUMN_NAME IN ('alasan_dilewati', 'batas_konfirmasi'))
			     OR (TABLE_NAME = 'permintaan_perubahan_detail'
			         AND COLUMN_NAME = 'daftar_tunggu_id')
			  )`)
		if err != nil {
			return
		}
		defer rows.Close()

		for rows.Next() {
			var tabel, kolom string
			if rows.Scan(&tabel, &kolom) != nil {
				continue
			}
			switch tabel + "." + kolom {
			case "daftar_tunggu.alasan_dilewati":
				r.skema.alasanDilewati = true
			case "daftar_tunggu.batas_konfirmasi":
				r.skema.batasKonfirmasi = true
			case "permintaan_perubahan_detail.daftar_tunggu_id":
				r.skema.daftarTungguIDDetail = true
			}
		}
	})
	return r.skema
}

// kondisiDitahan: kursi yang sedang ditahan (menunggu konfirmasi mahasiswa
// atau menunggu keputusan dosen wali). Tidak dihitung sebagai sisa kuota.
func kondisiDitahan(s skemaInfo) string {
	kondisi := `dt.status IN ('MenungguKonfirmasi', 'Ditawarkan')`
	if s.daftarTungguIDDetail {
		kondisi += ` OR (dt.status = 'Diterima' AND EXISTS (
			SELECT 1
			FROM permintaan_perubahan_detail pd
			JOIN permintaan_perubahan pp ON pp.id = pd.permintaan_id
			WHERE pd.daftar_tunggu_id = dt.id
			  AND pp.jenis_perubahan = 'Tambah Kelas'
			  AND pp.status = 'Menunggu'))`
	}
	return kondisi
}

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// ---------------------------------------------------------------- semester

func (r *Repository) ListSemester(ctx context.Context) ([]SemesterInfo, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tahun_akademik, jenis, status_aktif
		FROM semester
		ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []SemesterInfo{}
	for rows.Next() {
		var s SemesterInfo
		var tahun, jenis string
		var aktif bool
		if err := rows.Scan(&s.ID, &tahun, &jenis, &aktif); err != nil {
			return nil, err
		}
		s.Label = tahun + " " + jenis
		s.Aktif = aktif
		list = append(list, s)
	}
	return list, rows.Err()
}

// ResolveSemester memakai semester yang diminta, atau semester aktif bila 0.
func (r *Repository) ResolveSemester(ctx context.Context, id int) (*SemesterInfo, error) {
	var query string
	var args []any
	if id > 0 {
		query = `SELECT id, tahun_akademik, jenis, status_aktif FROM semester WHERE id = ?`
		args = []any{id}
	} else {
		query = `SELECT id, tahun_akademik, jenis, status_aktif FROM semester
		         WHERE status_aktif = 1 ORDER BY id DESC LIMIT 1`
	}

	var s SemesterInfo
	var tahun, jenis string
	var aktif bool
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&s.ID, &tahun, &jenis, &aktif)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSemesterNotFound
	}
	if err != nil {
		return nil, err
	}
	s.Label = tahun + " " + jenis
	s.Aktif = aktif
	return &s, nil
}

// -------------------------------------------------------------------- kelas

const selectKelasRekap = `
	SELECT k.id, mk.kode_mk, mk.nama, mk.kurikulum, mk.sks, k.kode_paralel,
	       COALESCE(k.dosen_pengampu, '-'),
	       COALESCE((
	           SELECT GROUP_CONCAT(
	                      CONCAT(j.hari, ' ',
	                             TIME_FORMAT(j.jam_mulai, '%H:%i'), '-',
	                             TIME_FORMAT(j.jam_selesai, '%H:%i'),
	                             IFNULL(CONCAT(' (', j.ruang, ')'), ''))
	                      ORDER BY FIELD(j.hari, 'Senin','Selasa','Rabu','Kamis','Jumat'),
	                               j.jam_mulai
	                      SEPARATOR '; ')
	           FROM jadwal_kelas j
	           WHERE j.kelas_id = k.id
	       ), '-'),
	       k.kuota, k.terisi,
	       (SELECT COUNT(*) FROM krs_detail kd
	         WHERE kd.kelas_id = k.id AND kd.status = 'Terdaftar') AS peserta,
	       (SELECT COUNT(*) FROM daftar_tunggu dt
	         WHERE dt.kelas_id = k.id AND (@@DITAHAN@@)) AS ditahan,
	       (SELECT COUNT(*) FROM daftar_tunggu dt
	         WHERE dt.kelas_id = k.id AND dt.status IN ('Menunggu', 'Dilewati')) AS antrean,
	       k.status
	FROM kelas k
	JOIN mata_kuliah mk ON mk.kode_mk = k.kode_mk
`

// kueriKelas memasang kondisi kursi ditahan sesuai skema yang terdeteksi.
// (Tidak memakai fmt.Sprintf karena query memuat karakter % pada TIME_FORMAT.)
func (r *Repository) kueriKelas() string {
	return strings.Replace(selectKelasRekap, "@@DITAHAN@@", kondisiDitahan(r.deteksiSkema()), 1)
}

func hitungKetersediaan(k *KelasRekap) {
	// Pendaftaran KRS (modul Arin) memeriksa kuota lewat kolom kelas.terisi,
	// sedangkan jumlah peserta di sini dihitung dari krs_detail. Agar rekap tidak
	// menyatakan "Tersedia" untuk kelas yang oleh sistem dianggap penuh,
	// dipakai nilai yang lebih besar di antara keduanya.
	terisi := k.Peserta
	if k.Terisi > terisi {
		terisi = k.Terisi
	}
	k.Sisa = k.Kuota - terisi - k.Ditahan
	if k.Sisa < 0 {
		k.Sisa = 0
	}
	if k.Sisa == 0 {
		k.Ketersediaan = "Penuh"
	} else {
		k.Ketersediaan = "Tersedia"
	}
}

func scanKelasRekap(rows *sql.Rows) ([]KelasRekap, error) {
	list := []KelasRekap{}
	for rows.Next() {
		var k KelasRekap
		if err := rows.Scan(
			&k.ID, &k.KodeMK, &k.NamaMK, &k.Kurikulum, &k.SKS, &k.KodeParalel,
			&k.Dosen, &k.Jadwal, &k.Kuota, &k.Terisi, &k.Peserta, &k.Ditahan, &k.Antrean,
			&k.StatusKelas,
		); err != nil {
			return nil, err
		}
		hitungKetersediaan(&k)
		list = append(list, k)
	}
	return list, rows.Err()
}

// ListKelas menghasilkan rekap per kelas sesuai filter.
func (r *Repository) ListKelas(ctx context.Context, semesterID int, f FilterKelas) ([]KelasRekap, error) {
	query := r.kueriKelas() +
		` WHERE k.semester_id = ?`
	args := []any{semesterID}

	if f.KodeMK != "" {
		query += ` AND mk.kode_mk = ?`
		args = append(args, f.KodeMK)
	}
	if f.Kurikulum != "" {
		query += ` AND mk.kurikulum = ?`
		args = append(args, f.Kurikulum)
	}
	if f.Dosen != "" {
		query += ` AND k.dosen_pengampu LIKE ?`
		args = append(args, "%"+escapeLike(f.Dosen)+"%")
	}
	query += ` ORDER BY mk.kode_mk, k.kode_paralel`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list, err := scanKelasRekap(rows)
	if err != nil {
		return nil, err
	}

	switch f.Ketersediaan {
	case "penuh", "tersedia":
		want := "Penuh"
		if f.Ketersediaan == "tersedia" {
			want = "Tersedia"
		}
		filtered := list[:0]
		for _, k := range list {
			if k.Ketersediaan == want {
				filtered = append(filtered, k)
			}
		}
		list = filtered
	}
	return list, nil
}

// GetKelas mengambil satu kelas lengkap dengan label semesternya.
func (r *Repository) GetKelas(ctx context.Context, kelasID int) (*KelasRekap, string, error) {
	query := r.kueriKelas() +
		` WHERE k.id = ?`

	rows, err := r.db.QueryContext(ctx, query, kelasID)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	list, err := scanKelasRekap(rows)
	if err != nil {
		return nil, "", err
	}
	if len(list) == 0 {
		return nil, "", ErrKelasNotFound
	}
	if err := rows.Close(); err != nil {
		return nil, "", err
	}

	var tahun, jenis string
	if err := r.db.QueryRowContext(ctx, `
		SELECT s.tahun_akademik, s.jenis
		FROM kelas k JOIN semester s ON s.id = k.semester_id
		WHERE k.id = ?`, kelasID).Scan(&tahun, &jenis); err != nil {
		return nil, "", err
	}
	return &list[0], tahun + " " + jenis, nil
}

// ------------------------------------------------------ peserta & antrean

func (r *Repository) ListPeserta(ctx context.Context, kelasID int) ([]PesertaRekap, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT m.nim, m.nama, m.angkatan, k.status
		FROM krs_detail kd
		JOIN krs k ON k.id = kd.krs_id
		JOIN mahasiswa m ON m.nim = k.nim
		WHERE kd.kelas_id = ? AND kd.status = 'Terdaftar'
		ORDER BY m.nim`, kelasID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []PesertaRekap{}
	for rows.Next() {
		var p PesertaRekap
		if err := rows.Scan(&p.NIM, &p.Nama, &p.Angkatan, &p.StatusKRS); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// ListDaftarTunggu mengurutkan antrean menurut waktu masuk (FIFO), lalu
// nomor antrean. Secara bawaan hanya antrean yang masih aktif.
func (r *Repository) ListDaftarTunggu(ctx context.Context, kelasID int, semua bool) ([]AntreanRekap, error) {
	s := r.deteksiSkema()

	alasan := `''`
	if s.alasanDilewati {
		alasan = `COALESCE(dt.alasan_dilewati, '')`
	}
	batas := `''`
	if s.batasKonfirmasi {
		batas = `COALESCE(DATE_FORMAT(dt.batas_konfirmasi, '%Y-%m-%d %H:%i'), '')`
	}

	query := `
		SELECT m.nim, m.nama,
		       DATE_FORMAT(dt.waktu_daftar, '%Y-%m-%d %H:%i:%s'),
		       dt.status, ` + alasan + `, ` + batas + `
		FROM daftar_tunggu dt
		JOIN mahasiswa m ON m.nim = dt.nim
		WHERE dt.kelas_id = ?`
	if !semua {
		query += ` AND dt.status IN ('Menunggu', 'Dilewati', 'MenungguKonfirmasi', 'Ditawarkan')`
	}
	query += ` ORDER BY dt.waktu_daftar ASC, dt.nomor_antrean ASC, dt.id ASC`

	rows, err := r.db.QueryContext(ctx, query, kelasID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []AntreanRekap{}
	for rows.Next() {
		var a AntreanRekap
		if err := rows.Scan(&a.NIM, &a.Nama, &a.WaktuDaftar, &a.Status,
			&a.AlasanDilewati, &a.BatasKonfirmasi); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

// ---------------------------------------------------------------- status KRS

// ListStatusKRS: seluruh mahasiswa aktif beserta status KRS semester tertentu.
// Mahasiswa yang belum punya KRS ditampilkan sebagai "Belum Mengisi".
func (r *Repository) ListStatusKRS(ctx context.Context, semesterID, dosenWaliID int) ([]StatusKRSRekap, error) {
	query := `
		SELECT m.nim, m.nama, m.angkatan, COALESCE(dw.nama, '-'),
		       COALESCE(k.status, 'Belum Mengisi'),
		       COALESCE(k.total_sks, 0), COALESCE(k.batas_sks, 0),
		       COALESCE(DATE_FORMAT(k.diajukan_pada, '%Y-%m-%d %H:%i'), ''),
		       COALESCE(DATE_FORMAT(k.disetujui_pada, '%Y-%m-%d %H:%i'), ''),
		       (SELECT p.selesai_krs FROM periode_krs p
		         WHERE p.semester_id = ? ORDER BY p.id DESC LIMIT 1),
		       (SELECT p.selesai_perubahan FROM periode_krs p
		         WHERE p.semester_id = ? ORDER BY p.id DESC LIMIT 1)
		FROM mahasiswa m
		LEFT JOIN dosen_wali dw ON dw.id = m.dosen_wali_id
		LEFT JOIN krs k ON k.nim = m.nim AND k.semester_id = ?
		WHERE m.status_aktif = 1`
	args := []any{semesterID, semesterID, semesterID}

	if dosenWaliID > 0 {
		query += ` AND m.dosen_wali_id = ?`
		args = append(args, dosenWaliID)
	}
	query += ` ORDER BY dw.nama, m.nim`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sekarang := time.Now()
	list := []StatusKRSRekap{}
	for rows.Next() {
		var s StatusKRSRekap
		var selesaiKRS, selesaiPerubahan sql.NullTime
		if err := rows.Scan(&s.NIM, &s.Nama, &s.Angkatan, &s.DosenWali, &s.Status,
			&s.TotalSKS, &s.BatasSKS, &s.Diajukan, &s.Disetujui,
			&selesaiKRS, &selesaiPerubahan); err != nil {
			return nil, err
		}
		s.Status = StatusEfektif(s.Status, selesaiKRS, selesaiPerubahan, sekarang)
		list = append(list, s)
	}
	return list, rows.Err()
}

// StatusEfektif menandai KRS yang kedaluwarsa (F-KRS-17) tanpa mengubah data:
//   - Draft menjadi Kedaluwarsa setelah masa pengisian KRS berakhir (selesai_krs).
//   - Diajukan menjadi Kedaluwarsa setelah seluruh masa perubahan berakhir
//     (selesai_perubahan), karena skema belum memiliki jendela persetujuan dosen wali.
//
// Status lain (Disetujui, Ditolak, Belum Mengisi) tidak berubah.
func StatusEfektif(status string, selesaiKRS, selesaiPerubahan sql.NullTime, sekarang time.Time) string {
	switch status {
	case "Draft":
		if selesaiKRS.Valid && sekarang.After(selesaiKRS.Time) {
			return "Kedaluwarsa"
		}
	case "Diajukan":
		if selesaiPerubahan.Valid && sekarang.After(selesaiPerubahan.Time) {
			return "Kedaluwarsa"
		}
	}
	return status
}

// ------------------------------------------------------------------- opsi

type opsiDosenWali struct {
	ID   int    `json:"id"`
	Nama string `json:"nama"`
}

type opsiMK struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

// Opsi menyiapkan isi dropdown filter pada halaman rekap.
func (r *Repository) Opsi(ctx context.Context, semesterID int) (map[string]any, error) {
	semester, err := r.ListSemester(ctx)
	if err != nil {
		return nil, err
	}

	mkRows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT mk.kode_mk, mk.nama, mk.kurikulum
		FROM kelas k JOIN mata_kuliah mk ON mk.kode_mk = k.kode_mk
		WHERE k.semester_id = ?
		ORDER BY mk.kode_mk`, semesterID)
	if err != nil {
		return nil, err
	}
	defer mkRows.Close()

	mataKuliah := []opsiMK{}
	kurikulumSet := map[string]bool{}
	kurikulum := []string{}
	for mkRows.Next() {
		var kode, nama, kur string
		if err := mkRows.Scan(&kode, &nama, &kur); err != nil {
			return nil, err
		}
		mataKuliah = append(mataKuliah, opsiMK{Kode: kode, Nama: nama})
		if !kurikulumSet[kur] {
			kurikulumSet[kur] = true
			kurikulum = append(kurikulum, kur)
		}
	}
	if err := mkRows.Err(); err != nil {
		return nil, err
	}

	dosenRows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT dosen_pengampu FROM kelas
		WHERE semester_id = ? AND dosen_pengampu IS NOT NULL AND dosen_pengampu <> ''
		ORDER BY dosen_pengampu`, semesterID)
	if err != nil {
		return nil, err
	}
	defer dosenRows.Close()

	dosen := []string{}
	for dosenRows.Next() {
		var nama string
		if err := dosenRows.Scan(&nama); err != nil {
			return nil, err
		}
		dosen = append(dosen, nama)
	}
	if err := dosenRows.Err(); err != nil {
		return nil, err
	}

	dwRows, err := r.db.QueryContext(ctx, `SELECT id, nama FROM dosen_wali ORDER BY nama`)
	if err != nil {
		return nil, err
	}
	defer dwRows.Close()

	dosenWali := []opsiDosenWali{}
	for dwRows.Next() {
		var d opsiDosenWali
		if err := dwRows.Scan(&d.ID, &d.Nama); err != nil {
			return nil, err
		}
		dosenWali = append(dosenWali, d)
	}
	if err := dwRows.Err(); err != nil {
		return nil, err
	}

	return map[string]any{
		"semester":    semester,
		"mata_kuliah": mataKuliah,
		"kurikulum":   kurikulum,
		"dosen":       dosen,
		"dosen_wali":  dosenWali,
	}, nil
}
