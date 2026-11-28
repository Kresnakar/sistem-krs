package krs

// MODUL ANGGOTA 6 (ITA) - validasi ulang KRS untuk dosen wali (F-KRS-10, F-KRS-14),
// riwayat nilai + IPS, dan status penguncian KRS (F-KRS-12, F-KRS-16, F-UBH-08).
//
// File ini hanya MEMBACA data. Aturan prasyarat memakai ulang
// Service.ValidasiPrasyarat (milik Hegar/Arin) agar tidak ada aturan ganda.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"
)

// Pelanggaran satu temuan validasi. Aturan berisi kode singkat, mis. PRASYARAT.
type Pelanggaran struct {
	Aturan string `json:"aturan"`
	KodeMK string `json:"kode_mk,omitempty"`
	Pesan  string `json:"pesan"`
}

type RiwayatNilaiItem struct {
	KodeMK     string  `json:"kode_mk"`
	NamaMK     string  `json:"nama_mk"`
	SKS        int     `json:"sks"`
	Semester   string  `json:"semester"`
	NilaiHuruf string  `json:"nilai_huruf"`
	Bobot      float64 `json:"bobot"`
	Lulus      bool    `json:"lulus"`
}

type IPSSemester struct {
	Semester string  `json:"semester"`
	SKS      int     `json:"sks"`
	IPS      float64 `json:"ips"`
}

// StatusKunci menjelaskan apakah KRS boleh diedit mahasiswa.
type StatusKunci struct {
	Terkunci   bool   `json:"terkunci"`
	Permanen   bool   `json:"permanen"`
	Tingkat    string `json:"tingkat"`
	Keterangan string `json:"keterangan"`
}

// LaporanValidasiKRS adalah bahan keputusan dosen wali.
type LaporanValidasiKRS struct {
	KRSID          int                `json:"krs_id"`
	NIM            string             `json:"nim"`
	NamaMhs        string             `json:"nama_mhs"`
	Status         string             `json:"status"`
	TotalSKS       int                `json:"total_sks"`
	BatasSKS       int                `json:"batas_sks"`
	IPSAcuan       float64            `json:"ips_acuan"`
	Valid          bool               `json:"valid"`
	Pelanggaran    []Pelanggaran      `json:"pelanggaran"`
	Peringatan     []Pelanggaran      `json:"peringatan"`
	RiwayatNilai   []RiwayatNilaiItem `json:"riwayat_nilai"`
	IPSPerSemester []IPSSemester      `json:"ips_per_semester"`
	Kunci          StatusKunci        `json:"kunci"`
}

type kelasDalamKRS struct {
	kelasID     int
	kodeMK      string
	namaMK      string
	sks         int
	paralel     string
	statusKelas string
}

func (s *Service) kelasTerdaftarKRS(ctx context.Context, krsID int) ([]kelasDalamKRS, error) {
	rows, err := s.repo.db.QueryContext(ctx, `
		SELECT k.id, mk.kode_mk, mk.nama, mk.sks, k.kode_paralel, k.status
		FROM krs_detail kd
		JOIN kelas k ON k.id = kd.kelas_id
		JOIN mata_kuliah mk ON mk.kode_mk = k.kode_mk
		WHERE kd.krs_id = ? AND kd.status = 'Terdaftar'
		ORDER BY kd.id`, krsID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []kelasDalamKRS{}
	for rows.Next() {
		var k kelasDalamKRS
		if err := rows.Scan(&k.kelasID, &k.kodeMK, &k.namaMK, &k.sks, &k.paralel, &k.statusKelas); err != nil {
			return nil, err
		}
		list = append(list, k)
	}
	return list, rows.Err()
}

// periksaKRS menjalankan ulang validasi pada isi KRS saat ini (F-KRS-14).
// Kembalian pertama = pelanggaran yang memblokir persetujuan,
// kedua = peringatan yang tidak memblokir (mis. mata kuliah sudah lulus, F-VAL-06),
// ketiga = total SKS hasil hitung ulang.
func (s *Service) periksaKRS(ctx context.Context, k *KRS) ([]Pelanggaran, []Pelanggaran, int, error) {
	pelanggaran := []Pelanggaran{}
	peringatan := []Pelanggaran{}

	kelas, err := s.kelasTerdaftarKRS(ctx, k.ID)
	if err != nil {
		return nil, nil, 0, err
	}
	if len(kelas) == 0 {
		pelanggaran = append(pelanggaran, Pelanggaran{
			Aturan: "KRS_KOSONG", Pesan: "KRS belum memuat satu kelas pun",
		})
	}

	total := 0
	perMK := map[string]int{}
	for _, c := range kelas {
		total += c.sks
		perMK[c.kodeMK]++

		if c.statusKelas == "Dibatalkan" {
			pelanggaran = append(pelanggaran, Pelanggaran{
				Aturan: "KELAS_DIBATALKAN", KodeMK: c.kodeMK,
				Pesan: fmt.Sprintf("Kelas %s %s (%s) sudah dibatalkan", c.kodeMK, c.namaMK, c.paralel),
			})
		}

		// Prasyarat: memakai aturan yang sudah ada.
		if err := s.ValidasiPrasyarat(ctx, k.ID, c.kelasID); err != nil {
			pelanggaran = append(pelanggaran, Pelanggaran{
				Aturan: "PRASYARAT", KodeMK: c.kodeMK,
				Pesan: fmt.Sprintf("%s %s: %s", c.kodeMK, c.namaMK, err.Error()),
			})
		}
	}

	// Duplikasi mata kuliah di dua kelas paralel (A-06, F-VAL-05).
	for _, c := range kelas {
		if perMK[c.kodeMK] > 1 {
			pelanggaran = append(pelanggaran, Pelanggaran{
				Aturan: "DUPLIKASI", KodeMK: c.kodeMK,
				Pesan: fmt.Sprintf("%s %s diambil di lebih dari satu kelas", c.kodeMK, c.namaMK),
			})
			perMK[c.kodeMK] = 0 // laporkan sekali saja
		}
	}

	// Bentrok jadwal: irisan mulai1 < selesai2 dan mulai2 < selesai1 (F-VAL-02).
	bentrok, err := s.temukanBentrok(ctx, k.ID)
	if err != nil {
		return nil, nil, 0, err
	}
	pelanggaran = append(pelanggaran, bentrok...)

	// Batas SKS (F-VAL-03). Total dihitung ulang dari kelas, bukan dari kolom total_sks.
	if k.BatasSKS > 0 && total > k.BatasSKS {
		pelanggaran = append(pelanggaran, Pelanggaran{
			Aturan: "BATAS_SKS",
			Pesan:  fmt.Sprintf("Total SKS %d melebihi batas %d", total, k.BatasSKS),
		})
	}
	if k.BatasSKS <= 0 {
		peringatan = append(peringatan, Pelanggaran{
			Aturan: "BATAS_SKS_KOSONG", Pesan: "Batas SKS belum ditetapkan pada KRS ini",
		})
	}

	// Peringatan: mata kuliah yang sudah pernah lulus (pengulangan perbaikan nilai diizinkan).
	lulus, err := s.mataKuliahSudahLulus(ctx, k.NIM)
	if err != nil {
		return nil, nil, 0, err
	}
	for _, c := range kelas {
		if lulus[c.kodeMK] {
			peringatan = append(peringatan, Pelanggaran{
				Aturan: "SUDAH_LULUS", KodeMK: c.kodeMK,
				Pesan: fmt.Sprintf("%s %s sudah pernah lulus (pengulangan untuk perbaikan nilai)", c.kodeMK, c.namaMK),
			})
		}
	}

	return pelanggaran, peringatan, total, nil
}

func (s *Service) temukanBentrok(ctx context.Context, krsID int) ([]Pelanggaran, error) {
	rows, err := s.repo.db.QueryContext(ctx, `
		SELECT mk1.kode_mk, mk1.nama, k1.kode_paralel,
		       mk2.kode_mk, mk2.nama, k2.kode_paralel,
		       a.hari,
		       TIME_FORMAT(a.jam_mulai, '%H:%i'), TIME_FORMAT(a.jam_selesai, '%H:%i'),
		       TIME_FORMAT(b.jam_mulai, '%H:%i'), TIME_FORMAT(b.jam_selesai, '%H:%i')
		FROM krs_detail d1
		JOIN krs_detail d2
		  ON d2.krs_id = d1.krs_id AND d2.kelas_id > d1.kelas_id AND d2.status = 'Terdaftar'
		JOIN jadwal_kelas a ON a.kelas_id = d1.kelas_id
		JOIN jadwal_kelas b ON b.kelas_id = d2.kelas_id
		  AND b.hari = a.hari
		  AND a.jam_mulai < b.jam_selesai
		  AND b.jam_mulai < a.jam_selesai
		JOIN kelas k1 ON k1.id = d1.kelas_id
		JOIN kelas k2 ON k2.id = d2.kelas_id
		JOIN mata_kuliah mk1 ON mk1.kode_mk = k1.kode_mk
		JOIN mata_kuliah mk2 ON mk2.kode_mk = k2.kode_mk
		WHERE d1.krs_id = ? AND d1.status = 'Terdaftar'
		ORDER BY a.hari, a.jam_mulai`, krsID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Pelanggaran{}
	for rows.Next() {
		var kode1, nama1, par1, kode2, nama2, par2, hari, m1, s1, m2, s2 string
		if err := rows.Scan(&kode1, &nama1, &par1, &kode2, &nama2, &par2, &hari, &m1, &s1, &m2, &s2); err != nil {
			return nil, err
		}
		list = append(list, Pelanggaran{
			Aturan: "BENTROK", KodeMK: kode1,
			Pesan: fmt.Sprintf("Jadwal bentrok pada %s: %s %s (%s, %s-%s) dengan %s %s (%s, %s-%s)",
				hari, kode1, nama1, par1, m1, s1, kode2, nama2, par2, m2, s2),
		})
	}
	return list, rows.Err()
}

func (s *Service) mataKuliahSudahLulus(ctx context.Context, nim string) (map[string]bool, error) {
	rows, err := s.repo.db.QueryContext(ctx,
		`SELECT DISTINCT kode_mk FROM riwayat_nilai WHERE nim = ? AND lulus = 1`, nim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hasil := map[string]bool{}
	for rows.Next() {
		var kode string
		if err := rows.Scan(&kode); err != nil {
			return nil, err
		}
		hasil[kode] = true
	}
	return hasil, rows.Err()
}

// riwayatNilaiMahasiswa mengambil riwayat nilai dan menghitung IPS per semester
// dengan rumus F-NIL-05: sum(bobot x SKS) / sum(SKS).
func (s *Service) riwayatNilaiMahasiswa(ctx context.Context, nim string) ([]RiwayatNilaiItem, []IPSSemester, error) {
	rows, err := s.repo.db.QueryContext(ctx, `
		SELECT r.semester_id, CONCAT(sm.tahun_akademik, ' ', sm.jenis),
		       r.kode_mk, mk.nama, mk.sks, r.nilai_huruf, r.bobot, r.lulus
		FROM riwayat_nilai r
		JOIN mata_kuliah mk ON mk.kode_mk = r.kode_mk
		JOIN semester sm ON sm.id = r.semester_id
		WHERE r.nim = ?
		ORDER BY r.semester_id, r.kode_mk`, nim)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	type akum struct {
		label    string
		sks      int
		bobotSKS float64
	}
	riwayat := []RiwayatNilaiItem{}
	perSemester := map[int]*akum{}
	urutan := []int{}

	for rows.Next() {
		var semID int
		var it RiwayatNilaiItem
		if err := rows.Scan(&semID, &it.Semester, &it.KodeMK, &it.NamaMK, &it.SKS,
			&it.NilaiHuruf, &it.Bobot, &it.Lulus); err != nil {
			return nil, nil, err
		}
		riwayat = append(riwayat, it)

		a := perSemester[semID]
		if a == nil {
			a = &akum{label: it.Semester}
			perSemester[semID] = a
			urutan = append(urutan, semID)
		}
		a.sks += it.SKS
		a.bobotSKS += it.Bobot * float64(it.SKS)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	ips := []IPSSemester{}
	for _, id := range urutan {
		a := perSemester[id]
		if a.sks == 0 {
			continue
		}
		ips = append(ips, IPSSemester{
			Semester: a.label,
			SKS:      a.sks,
			IPS:      math.Round(a.bobotSKS/float64(a.sks)*100) / 100,
		})
	}
	return riwayat, ips, nil
}

// StatusKunciKRS: KRS berstatus Disetujui terkunci; mahasiswa hanya bisa mengubahnya
// lewat permintaan perubahan pada masa perubahan KRS. Setelah masa itu berakhir,
// kunci menjadi permanen dan perubahan hanya lewat Admin.
func (s *Service) StatusKunciKRS(ctx context.Context, k *KRS) (StatusKunci, error) {
	switch k.Status {
	case "Draft", "Ditolak":
		return StatusKunci{Tingkat: "Tidak terkunci",
			Keterangan: "KRS masih dapat diedit mahasiswa"}, nil
	case "Diajukan":
		return StatusKunci{Terkunci: true, Tingkat: "Terkunci sementara",
			Keterangan: "KRS tidak dapat diedit sambil menunggu keputusan dosen wali (mahasiswa dapat menarik kembali ke Draft)"}, nil
	case "Disetujui":
		var selesai sql.NullTime
		err := s.repo.db.QueryRowContext(ctx,
			`SELECT selesai_perubahan FROM periode_krs WHERE semester_id = ? ORDER BY id DESC LIMIT 1`,
			k.SemesterID).Scan(&selesai)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return StatusKunci{}, err
		}
		if selesai.Valid && !time.Now().Before(selesai.Time) {
			return StatusKunci{Terkunci: true, Permanen: true, Tingkat: "Terkunci permanen",
				Keterangan: "Masa perubahan KRS sudah berakhir; perubahan lanjutan hanya melalui Admin dengan alasan tercatat"}, nil
		}
		return StatusKunci{Terkunci: true, Tingkat: "Terkunci",
			Keterangan: "KRS disetujui; perubahan hanya melalui permintaan perubahan pada masa perubahan KRS"}, nil
	}
	return StatusKunci{Tingkat: k.Status}, nil
}

// LaporanValidasiKRS menyusun laporan lengkap untuk dosen wali pemilik bimbingan.
func (s *Service) LaporanValidasiKRS(ctx context.Context, krsID, dosenWaliID int) (*LaporanValidasiKRS, error) {
	k, err := s.repo.GetKRSForDosen(ctx, krsID, dosenWaliID) // memastikan KRS bimbingan dosen ini
	if err != nil {
		return nil, err
	}

	var nama string
	if err := s.repo.db.QueryRowContext(ctx, `SELECT nama FROM mahasiswa WHERE nim = ?`, k.NIM).Scan(&nama); err != nil {
		return nil, err
	}

	pelanggaran, peringatan, total, err := s.periksaKRS(ctx, k)
	if err != nil {
		return nil, err
	}
	riwayat, ips, err := s.riwayatNilaiMahasiswa(ctx, k.NIM)
	if err != nil {
		return nil, err
	}
	kunci, err := s.StatusKunciKRS(ctx, k)
	if err != nil {
		return nil, err
	}

	return &LaporanValidasiKRS{
		KRSID: k.ID, NIM: k.NIM, NamaMhs: nama, Status: k.Status,
		TotalSKS: total, BatasSKS: k.BatasSKS, IPSAcuan: k.IPSAcuan,
		Valid:       len(pelanggaran) == 0,
		Pelanggaran: pelanggaran, Peringatan: peringatan,
		RiwayatNilai: riwayat, IPSPerSemester: ips, Kunci: kunci,
	}, nil
}
