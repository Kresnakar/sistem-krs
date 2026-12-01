-- =========================================================
-- SEED LENGKAP: HANYA ANGKATAN 2024, 2 DOSEN WALI (IDEMPOTENT)
-- =========================================================

START TRANSACTION;

INSERT INTO dosen_wali (id, nidn, nama) VALUES
(1, '0012088501', 'Dr. Andi Pratama, S.Kom., M.Kom.'),
(2, '0021098702', 'Rina Wulandari, S.Kom., M.Cs.')
ON DUPLICATE KEY UPDATE
    nidn = VALUES(nidn),
    nama = VALUES(nama);

INSERT INTO semester (id, tahun_akademik, jenis, status_aktif) VALUES
(1, '2024/2025', 'Ganjil', 0),
(2, '2024/2025', 'Genap', 0),
(3, '2025/2026', 'Ganjil', 0),
(4, '2025/2026', 'Genap', 0),
(5, '2026/2027', 'Ganjil', 0),
(6, '2026/2027', 'Genap', 1)
ON DUPLICATE KEY UPDATE
    tahun_akademik = VALUES(tahun_akademik),
    jenis = VALUES(jenis),
    status_aktif = VALUES(status_aktif);

INSERT INTO mahasiswa (nim, nama, angkatan, kurikulum, dosen_wali_id, status_aktif) VALUES
('240001', 'Citra Ayu Maharani', 2024, '2024', 1, 1),
('240002', 'Daffa Pratama', 2024, '2024', 1, 1),
('240003', 'Eka Permata', 2024, '2024', 1, 1),
('240004', 'Farhan Akbar', 2024, '2024', 2, 1),
('240005', 'Gita Safitri', 2024, '2024', 2, 1),
('240006', 'Hana Putri', 2024, '2024', 2, 1)
ON DUPLICATE KEY UPDATE
    nama = VALUES(nama),
    angkatan = VALUES(angkatan),
    kurikulum = VALUES(kurikulum),
    dosen_wali_id = VALUES(dosen_wali_id),
    status_aktif = VALUES(status_aktif);

INSERT INTO mata_kuliah (kode_mk, nama, sks, kurikulum, aktif) VALUES
('IK001', 'Pemrograman Dasar', 3, 2013, 1),
('IK002', 'Pemrograman Lanjutan', 3, 2013, 1),
('IF001', 'Algoritma Pemrograman', 3, '2024', 1),
('IF002', 'Sistem Operasi', 2, '2024', 1),
('IF003', 'Kalkulus', 3, '2024', 1),
('IF011', 'Struktur Data', 3, '2024', 1),
('IF012', 'Aljabar Linear', 3, '2024', 1),
('IF013', 'Statistika', 2, '2024', 1),
('IF021', 'Basis Data', 3, '2024', 1),
('IF022', 'Jaringan Komputer', 3, '2024', 1),
('IF023', 'Analisis Algoritma', 3, '2024', 1),
('IF031', 'Kecerdasan Buatan', 3, '2024', 1),
('IF032', 'Pengolahan Citra', 3, '2024', 1),
('IF033', 'Rekayasa Perangkat Lunak', 3, '2024', 1),
('IF041', 'Pemrograman Web', 3, '2024', 1),
('IF042', 'Kriptografi', 3, '2024', 1),
('IF043', 'Grafika Komputer', 2, '2024', 1),
('IF051', 'Pemrograman Mobile', 3, '2024', 1),
('IF052', 'Keamanan Jaringan', 3, '2024', 1),
('IF053', 'Komputasi Awan', 3, '2024', 1)
ON DUPLICATE KEY UPDATE
    nama = VALUES(nama),
    sks = VALUES(sks),
    kurikulum = VALUES(kurikulum),
    aktif = VALUES(aktif);

INSERT INTO skala_nilai (nilai_huruf, bobot, lulus) VALUES
('A', 4.0, 1),
('AB', 3.5, 1),
('B', 3.0, 1),
('BC', 2.5, 1),
('C', 2.0, 1),
('D', 1.0, 0),
('E', 0.0, 0)
ON DUPLICATE KEY UPDATE
    bobot = VALUES(bobot),
    lulus = VALUES(lulus);

INSERT INTO periode_krs (id, semester_id, mulai_krs, selesai_krs, mulai_perubahan, selesai_perubahan, tanggal_mulai_kuliah) VALUES
(1, 1, '2024-08-01 08:00:00', '2024-08-12 23:59:59', '2024-08-13 08:00:00', '2024-08-19 23:59:59', '2024-08-26'),
(2, 2, '2025-01-20 08:00:00', '2025-01-31 23:59:59', '2025-02-01 08:00:00', '2025-02-07 23:59:59', '2025-02-10'),
(3, 3, '2025-08-01 08:00:00', '2025-08-12 23:59:59', '2025-08-13 08:00:00', '2025-08-19 23:59:59', '2025-08-25'),
(4, 4, '2026-01-15 08:00:00', '2026-01-26 23:59:59', '2026-01-27 08:00:00', '2026-02-02 23:59:59', '2026-02-09'),
(5, 5, '2026-11-20 08:00:00', '2026-12-05 23:59:59', '2026-11-25 08:00:00', '2026-12-15 23:59:59', '2026-12-01'),
(6, 6, '2027-01-15 08:00:00', '2027-01-26 23:59:59', '2027-01-27 08:00:00', '2027-02-02 23:59:59', '2027-02-08')
ON DUPLICATE KEY UPDATE
    semester_id = VALUES(semester_id),
    mulai_krs = VALUES(mulai_krs),
    selesai_krs = VALUES(selesai_krs),
    mulai_perubahan = VALUES(mulai_perubahan),
    selesai_perubahan = VALUES(selesai_perubahan),
    tanggal_mulai_kuliah = VALUES(tanggal_mulai_kuliah);

INSERT INTO kesetaraan_mk (mk_lama, mk_baru, keterangan) VALUES
('IK001', 'IF001', 'Pemrograman Dasar ke Algoritma Pemrograman'),
('IK002', 'IF011', 'Pemrograman Lanjutan ke Struktur Data')
ON DUPLICATE KEY UPDATE
    mk_baru = VALUES(mk_baru),
    keterangan = VALUES(keterangan);

INSERT INTO prasyarat_node (id, kode_mk, kode_mk_syarat, nilai_minimal) VALUES
(1, 'IF023', 'IF001', 'C'),
(2, 'IF023', 'IF011', 'C'),
(3, 'IF031', 'IF013', 'C')
ON DUPLICATE KEY UPDATE
    kode_mk = VALUES(kode_mk),
    kode_mk_syarat = VALUES(kode_mk_syarat),
    nilai_minimal = VALUES(nilai_minimal);

INSERT INTO kelas (id, kode_mk, semester_id, kode_paralel, dosen_pengampu, kuota, terisi, status) VALUES
(1,  'IF001', 1, 'A', 'Dr. Andi Pratama, S.Kom., M.Kom.', 3, 3, 1),
(2,  'IF002', 1, 'A', 'Rina Wulandari, S.Kom., M.Cs.',   3, 0, 1),
(3,  'IF003', 1, 'A', 'Rina Wulandari, S.Kom., M.Cs.',   3, 3, 1),
(4,  'IF011', 2, 'A', 'Dr. Andi Pratama, S.Kom., M.Kom.', 6, 6, 1),
(5,  'IF012', 2, 'A', 'Rina Wulandari, S.Kom., M.Cs.',   6, 6, 1),
(6,  'IF013', 2, 'A', 'Rina Wulandari, S.Kom., M.Cs.',   6, 0, 1),
(7,  'IF021', 3, 'A', 'Dr. Andi Pratama, S.Kom., M.Kom.', 6, 6, 1),
(8,  'IF022', 3, 'A', 'Rina Wulandari, S.Kom., M.Cs.',   6, 6, 1),
(9,  'IF023', 3, 'A', 'Rina Wulandari, S.Kom., M.Cs.',   6, 0, 1),
(10, 'IF031', 4, 'A', 'Dr. Andi Pratama, S.Kom., M.Kom.', 6, 6, 1),
(11, 'IF032', 4, 'A', 'Rina Wulandari, S.Kom., M.Cs.',   6, 6, 1),
(12, 'IF033', 4, 'A', 'Rina Wulandari, S.Kom., M.Cs.',   6, 0, 1),
(13, 'IF041', 5, 'A', 'Dr. Andi Pratama, S.Kom., M.Kom.', 3, 3, 1),
(14, 'IF042', 5, 'A', 'Rina Wulandari, S.Kom., M.Cs.',   3, 3, 1),
(15, 'IF043', 5, 'A', 'Rina Wulandari, S.Kom., M.Cs.',   3, 0, 1),
(16, 'IF051', 6, 'A', 'Dr. Andi Pratama, S.Kom., M.Kom.', 3, 0, 1),
(17, 'IF052', 6, 'A', 'Rina Wulandari, S.Kom., M.Cs.',   3, 0, 1),
(18, 'IF053', 6, 'A', 'Rina Wulandari, S.Kom., M.Cs.',   3, 0, 1),
(19, 'IF001', 1, 'B', 'Dr. Andi Pratama, S.Kom., M.Kom.', 3, 3, 1),
(20, 'IF002', 1, 'B', 'Rina Wulandari, S.Kom., M.Cs.',   3, 0, 1),
(21, 'IF003', 1, 'B', 'Rina Wulandari, S.Kom., M.Cs.',   3, 3, 1),
(22, 'IF011', 2, 'B', 'Dr. Andi Pratama, S.Kom., M.Kom.', 6, 0, 1),
(23, 'IF012', 2, 'B', 'Rina Wulandari, S.Kom., M.Cs.',   6, 0, 1),
(24, 'IF013', 2, 'B', 'Rina Wulandari, S.Kom., M.Cs.',   6, 0, 1),
(25, 'IF021', 3, 'B', 'Dr. Andi Pratama, S.Kom., M.Kom.', 6, 0, 1),
(26, 'IF022', 3, 'B', 'Rina Wulandari, S.Kom., M.Cs.',   6, 0, 1),
(27, 'IF023', 3, 'B', 'Rina Wulandari, S.Kom., M.Cs.',   6, 0, 1),
(28, 'IF031', 4, 'B', 'Dr. Andi Pratama, S.Kom., M.Kom.', 6, 0, 1),
(29, 'IF032', 4, 'B', 'Rina Wulandari, S.Kom., M.Cs.',   6, 0, 1),
(30, 'IF033', 4, 'B', 'Rina Wulandari, S.Kom., M.Cs.',   6, 0, 1),
(31, 'IF041', 5, 'B', 'Dr. Andi Pratama, S.Kom., M.Kom.', 3, 3, 1),
(32, 'IF042', 5, 'B', 'Rina Wulandari, S.Kom., M.Cs.',   3, 3, 1),
(33, 'IF043', 5, 'B', 'Rina Wulandari, S.Kom., M.Cs.',   3, 0, 1),
(34, 'IF051', 6, 'B', 'Dr. Andi Pratama, S.Kom., M.Kom.', 3, 3, 1),
(35, 'IF052', 6, 'B', 'Rina Wulandari, S.Kom., M.Cs.',   3, 3, 1),
(36, 'IF053', 6, 'B', 'Rina Wulandari, S.Kom., M.Cs.',   3, 3, 1)
ON DUPLICATE KEY UPDATE
    kode_mk = VALUES(kode_mk),
    semester_id = VALUES(semester_id),
    kode_paralel = VALUES(kode_paralel),
    dosen_pengampu = VALUES(dosen_pengampu),
    kuota = VALUES(kuota),
    terisi = VALUES(terisi),
    status = VALUES(status);

INSERT INTO jadwal_kelas (id, kelas_id, hari, jam_mulai, jam_selesai, ruang) VALUES
(1, 1, 'Senin', '13:00:00', '14:40:00', 'D2-101'),
(2, 2, 'Selasa', '15:00:00', '16:40:00', 'D3-102'),
(3, 3, 'Rabu', '08:00:00', '09:40:00', 'D4-103'),
(4, 4, 'Senin', '10:00:00', '11:40:00', 'D5-104'),
(5, 5, 'Selasa', '13:00:00', '14:40:00', 'D1-105'),
(6, 6, 'Rabu', '15:00:00', '16:40:00', 'D2-106'),
(7, 7, 'Kamis', '08:00:00', '09:40:00', 'D3-107'),
(8, 8, 'Jumat', '10:00:00', '11:40:00', 'D4-108'),
(9, 9, 'Senin', '13:00:00', '14:40:00', 'D5-109'),
(10, 10, 'Selasa', '15:00:00', '16:40:00', 'D1-110'),
(11, 11, 'Rabu', '08:00:00', '09:40:00', 'D2-111'),
(12, 12, 'Kamis', '10:00:00', '11:40:00', 'D3-112'),
(13, 13, 'Jumat', '13:00:00', '14:40:00', 'D4-113'),
(14, 14, 'Senin', '15:00:00', '16:40:00', 'D5-114'),
(15, 15, 'Selasa', '08:00:00', '09:40:00', 'D1-115'),
(16, 16, 'Rabu', '10:00:00', '11:40:00', 'D2-116'),
(17, 17, 'Kamis', '13:00:00', '14:40:00', 'D3-117'),
(18, 18, 'Jumat', '15:00:00', '16:40:00', 'D4-118'),
(19, 19, 'Senin', '08:00:00', '09:40:00', 'D5-119'),
(20, 20, 'Selasa', '10:00:00', '11:40:00', 'D1-120'),
(21, 21, 'Rabu', '13:00:00', '14:40:00', 'D2-121'),
(22, 22, 'Kamis', '15:00:00', '16:40:00', 'D3-122'),
(23, 23, 'Jumat', '08:00:00', '09:40:00', 'D4-123'),
(24, 24, 'Senin', '10:00:00', '11:40:00', 'D5-124'),
(25, 25, 'Selasa', '13:00:00', '14:40:00', 'D1-125'),
(26, 26, 'Rabu', '15:00:00', '16:40:00', 'D2-126'),
(27, 27, 'Kamis', '08:00:00', '09:40:00', 'D3-127'),
(28, 28, 'Jumat', '10:00:00', '11:40:00', 'D4-128'),
(29, 29, 'Senin', '13:00:00', '14:40:00', 'D5-129'),
(30, 30, 'Selasa', '15:00:00', '16:40:00', 'D1-130'),
(31, 31, 'Rabu', '08:00:00', '09:40:00', 'D2-131'),
(32, 32, 'Kamis', '10:00:00', '11:40:00', 'D3-132'),
(33, 33, 'Jumat', '13:00:00', '14:40:00', 'D4-133'),
(34, 34, 'Senin', '15:00:00', '16:40:00', 'D5-134'),
(35, 35, 'Selasa', '08:00:00', '09:40:00', 'D1-135'),
(36, 36, 'Rabu', '10:00:00', '11:40:00', 'D2-136')
ON DUPLICATE KEY UPDATE
    kelas_id = VALUES(kelas_id),
    hari = VALUES(hari),
    jam_mulai = VALUES(jam_mulai),
    jam_selesai = VALUES(jam_selesai),
    ruang = VALUES(ruang);

-- Bersihkan KRS semester 6 milik 240001 & 240002 (belum buat draft sama sekali) serta baris uji tambahan
DELETE kd FROM krs_detail kd
JOIN krs kr ON kr.id = kd.krs_id
WHERE kr.semester_id = 6
  AND (kr.nim IN ('240001', '240002') OR kd.id > 72);

DELETE FROM krs
WHERE semester_id = 6
  AND (nim IN ('240001', '240002') OR id > 60);

INSERT INTO krs (id, nim, semester_id, status, dosen_wali_id, ips_acuan, batas_sks, total_sks, diajukan_pada, disetujui_pada, catatan_penolakan) VALUES
(1,  '240001', 1, 'Disetujui', 1, 0.00, 24, 6, '2024-08-01 09:00:00', '2024-08-01 10:00:00', NULL),
(2,  '240002', 1, 'Disetujui', 1, 0.00, 24, 6, '2024-08-01 09:10:00', '2024-08-01 10:10:00', NULL),
(3,  '240003', 1, 'Disetujui', 1, 0.00, 24, 6, '2024-08-01 09:20:00', '2024-08-01 10:20:00', NULL),
(4,  '240004', 1, 'Disetujui', 2, 0.00, 24, 6, '2024-08-01 09:30:00', '2024-08-01 10:30:00', NULL),
(5,  '240005', 1, 'Disetujui', 2, 0.00, 24, 6, '2024-08-01 09:40:00', '2024-08-01 10:40:00', NULL),
(6,  '240006', 1, 'Disetujui', 2, 0.00, 24, 6, '2024-08-01 09:50:00', '2024-08-01 10:50:00', NULL),

(19, '240001', 2, 'Disetujui', 1, 3.50, 24, 6, '2025-01-20 09:00:00', '2025-01-20 10:00:00', NULL),
(20, '240002', 2, 'Disetujui', 1, 3.50, 24, 6, '2025-01-20 09:10:00', '2025-01-20 10:10:00', NULL),
(21, '240003', 2, 'Disetujui', 1, 3.50, 24, 6, '2025-01-20 09:20:00', '2025-01-20 10:20:00', NULL),
(22, '240004', 2, 'Disetujui', 2, 3.50, 24, 6, '2025-01-20 09:30:00', '2025-01-20 10:30:00', NULL),
(23, '240005', 2, 'Disetujui', 2, 3.50, 24, 6, '2025-01-20 09:40:00', '2025-01-20 10:40:00', NULL),
(24, '240006', 2, 'Disetujui', 2, 3.50, 24, 6, '2025-01-20 09:50:00', '2025-01-20 10:50:00', NULL),

(31, '240001', 3, 'Disetujui', 1, 3.50, 24, 6, '2025-08-01 09:00:00', '2025-08-01 10:00:00', NULL),
(32, '240002', 3, 'Disetujui', 1, 3.50, 24, 6, '2025-08-01 09:10:00', '2025-08-01 10:10:00', NULL),
(33, '240003', 3, 'Disetujui', 1, 3.50, 24, 6, '2025-08-01 09:20:00', '2025-08-01 10:20:00', NULL),
(34, '240004', 3, 'Disetujui', 2, 3.50, 24, 6, '2025-08-01 09:30:00', '2025-08-01 10:30:00', NULL),
(35, '240005', 3, 'Disetujui', 2, 3.50, 24, 6, '2025-08-01 09:40:00', '2025-08-01 10:40:00', NULL),
(36, '240006', 3, 'Disetujui', 2, 3.50, 24, 6, '2025-08-01 09:50:00', '2025-08-01 10:50:00', NULL),

(43, '240001', 4, 'Disetujui', 1, 3.50, 24, 6, '2026-01-20 09:00:00', '2026-01-20 10:00:00', NULL),
(44, '240002', 4, 'Disetujui', 1, 3.50, 24, 6, '2026-01-20 09:10:00', '2026-01-20 10:10:00', NULL),
(45, '240003', 4, 'Disetujui', 1, 3.50, 24, 6, '2026-01-20 09:20:00', '2026-01-20 10:20:00', NULL),
(46, '240004', 4, 'Disetujui', 2, 3.50, 24, 6, '2026-01-20 09:30:00', '2026-01-20 10:30:00', NULL),
(47, '240005', 4, 'Disetujui', 2, 3.50, 24, 6, '2026-01-20 09:40:00', '2026-01-20 10:40:00', NULL),
(48, '240006', 4, 'Disetujui', 2, 3.50, 24, 6, '2026-01-20 09:50:00', '2026-01-20 10:50:00', NULL),

(49, '240001', 5, 'Disetujui', 1, 3.50, 24, 6, '2026-11-20 09:00:00', '2026-11-20 10:00:00', NULL),
(50, '240002', 5, 'Disetujui', 1, 3.50, 24, 6, '2026-11-20 09:10:00', '2026-11-20 10:10:00', NULL),
(51, '240003', 5, 'Disetujui', 1, 3.50, 24, 6, '2026-11-20 09:20:00', '2026-11-20 10:20:00', NULL),
(52, '240004', 5, 'Disetujui', 2, 3.50, 24, 6, '2026-11-20 09:30:00', '2026-11-20 10:30:00', NULL),
(53, '240005', 5, 'Disetujui', 2, 3.50, 24, 6, '2026-11-20 09:40:00', '2026-11-20 10:40:00', NULL),
(54, '240006', 5, 'Disetujui', 2, 3.50, 24, 6, '2026-11-20 09:50:00', '2026-11-20 10:50:00', NULL),

(57, '240003', 6, 'Diajukan',  1, 3.50, 24, 9, '2027-01-15 09:20:00', NULL, NULL),
(58, '240004', 6, 'Disetujui', 2, 3.50, 24, 9, '2027-01-15 09:30:00', '2027-01-15 10:30:00', NULL),
(59, '240005', 6, 'Disetujui', 2, 3.50, 24, 9, '2027-01-15 09:40:00', '2027-01-15 10:40:00', NULL),
(60, '240006', 6, 'Disetujui', 2, 3.50, 24, 9, '2027-01-15 09:50:00', '2027-01-15 10:50:00', NULL)
ON DUPLICATE KEY UPDATE
    nim = VALUES(nim),
    semester_id = VALUES(semester_id),
    status = VALUES(status),
    dosen_wali_id = VALUES(dosen_wali_id),
    ips_acuan = VALUES(ips_acuan),
    batas_sks = VALUES(batas_sks),
    total_sks = VALUES(total_sks),
    diajukan_pada = VALUES(diajukan_pada),
    disetujui_pada = VALUES(disetujui_pada),
    catatan_penolakan = VALUES(catatan_penolakan);

INSERT INTO krs_detail
    (id, krs_id, kelas_id, status, jenis_perubahan, status_persetujuan)
VALUES
    (1, 1, 1, 'Terdaftar', 'Awal', 'Final'),
    (2, 1, 3, 'Terdaftar', 'Awal', 'Final'),
    (3, 2, 1, 'Terdaftar', 'Awal', 'Final'),
    (4, 2, 3, 'Terdaftar', 'Awal', 'Final'),
    (5, 3, 1, 'Terdaftar', 'Awal', 'Final'),
    (6, 3, 3, 'Terdaftar', 'Awal', 'Final'),
    (7, 4, 19, 'Terdaftar', 'Awal', 'Final'),
    (8, 4, 21, 'Terdaftar', 'Awal', 'Final'),
    (9, 5, 19, 'Terdaftar', 'Awal', 'Final'),
    (10, 5, 21, 'Terdaftar', 'Awal', 'Final'),
    (11, 6, 19, 'Terdaftar', 'Awal', 'Final'),
    (12, 6, 21, 'Terdaftar', 'Awal', 'Final'),

    (13, 19, 4, 'Terdaftar', 'Awal', 'Final'),
    (14, 19, 5, 'Terdaftar', 'Awal', 'Final'),
    (15, 20, 4, 'Terdaftar', 'Awal', 'Final'),
    (16, 20, 5, 'Terdaftar', 'Awal', 'Final'),
    (17, 21, 4, 'Terdaftar', 'Awal', 'Final'),
    (18, 21, 5, 'Terdaftar', 'Awal', 'Final'),
    (19, 22, 4, 'Terdaftar', 'Awal', 'Final'),
    (20, 22, 5, 'Terdaftar', 'Awal', 'Final'),
    (21, 23, 4, 'Terdaftar', 'Awal', 'Final'),
    (22, 23, 5, 'Terdaftar', 'Awal', 'Final'),
    (23, 24, 4, 'Terdaftar', 'Awal', 'Final'),
    (24, 24, 5, 'Terdaftar', 'Awal', 'Final'),

    (25, 31, 7, 'Terdaftar', 'Awal', 'Final'),
    (26, 31, 8, 'Terdaftar', 'Awal', 'Final'),
    (27, 32, 7, 'Terdaftar', 'Awal', 'Final'),
    (28, 32, 8, 'Terdaftar', 'Awal', 'Final'),
    (29, 33, 7, 'Terdaftar', 'Awal', 'Final'),
    (30, 33, 8, 'Terdaftar', 'Awal', 'Final'),
    (31, 34, 7, 'Terdaftar', 'Awal', 'Final'),
    (32, 34, 8, 'Terdaftar', 'Awal', 'Final'),
    (33, 35, 7, 'Terdaftar', 'Awal', 'Final'),
    (34, 35, 8, 'Terdaftar', 'Awal', 'Final'),
    (35, 36, 7, 'Terdaftar', 'Awal', 'Final'),
    (36, 36, 8, 'Terdaftar', 'Awal', 'Final'),

    (37, 43, 10, 'Terdaftar', 'Awal', 'Final'),
    (38, 43, 11, 'Terdaftar', 'Awal', 'Final'),
    (39, 44, 10, 'Terdaftar', 'Awal', 'Final'),
    (40, 44, 11, 'Terdaftar', 'Awal', 'Final'),
    (41, 45, 10, 'Terdaftar', 'Awal', 'Final'),
    (42, 45, 11, 'Terdaftar', 'Awal', 'Final'),
    (43, 46, 10, 'Terdaftar', 'Awal', 'Final'),
    (44, 46, 11, 'Terdaftar', 'Awal', 'Final'),
    (45, 47, 10, 'Terdaftar', 'Awal', 'Final'),
    (46, 47, 11, 'Terdaftar', 'Awal', 'Final'),
    (47, 48, 10, 'Terdaftar', 'Awal', 'Final'),
    (48, 48, 11, 'Terdaftar', 'Awal', 'Final'),

    (49, 49, 13, 'Terdaftar', 'Awal', 'Final'),
    (50, 49, 14, 'Terdaftar', 'Awal', 'Final'),
    (51, 50, 13, 'Terdaftar', 'Awal', 'Final'),
    (52, 50, 14, 'Terdaftar', 'Awal', 'Final'),
    (53, 51, 13, 'Terdaftar', 'Awal', 'Final'),
    (54, 51, 14, 'Terdaftar', 'Awal', 'Final'),
    (55, 52, 31, 'Terdaftar', 'Awal', 'Final'),
    (56, 52, 32, 'Terdaftar', 'Awal', 'Final'),
    (57, 53, 31, 'Terdaftar', 'Awal', 'Final'),
    (58, 53, 32, 'Terdaftar', 'Awal', 'Final'),
    (59, 54, 31, 'Terdaftar', 'Awal', 'Final'),
    (60, 54, 32, 'Terdaftar', 'Awal', 'Final'),

    (61, 57, 16, 'Terdaftar', 'Awal', 'Final'),
    (62, 57, 17, 'Terdaftar', 'Awal', 'Final'),
    (63, 57, 18, 'Terdaftar', 'Awal', 'Final'),
    (64, 58, 34, 'Terdaftar', 'Awal', 'Final'),
    (65, 58, 35, 'Terdaftar', 'Awal', 'Final'),
    (66, 58, 36, 'Terdaftar', 'Awal', 'Final'),
    (67, 59, 34, 'Terdaftar', 'Awal', 'Final'),
    (68, 59, 35, 'Terdaftar', 'Awal', 'Final'),
    (69, 59, 36, 'Terdaftar', 'Awal', 'Final'),
    (70, 60, 34, 'Terdaftar', 'Awal', 'Final'),
    (71, 60, 35, 'Terdaftar', 'Awal', 'Final'),
    (72, 60, 36, 'Terdaftar', 'Awal', 'Final')
ON DUPLICATE KEY UPDATE
    krs_id = VALUES(krs_id),
    kelas_id = VALUES(kelas_id),
    status = VALUES(status),
    jenis_perubahan = VALUES(jenis_perubahan),
    status_persetujuan = VALUES(status_persetujuan);

INSERT INTO riwayat_nilai
    (nim, kode_mk, semester_id, nilai_huruf, bobot, lulus)
VALUES
    ('240001', 'IF001', 1, 'A', 4.00, 1),
    ('240001', 'IF003', 1, 'B', 3.00, 1),
    ('240001', 'IF011', 2, 'B', 3.00, 1),
    ('240001', 'IF012', 2, 'A', 4.00, 1),
    ('240001', 'IF021', 3, 'A', 4.00, 1),
    ('240001', 'IF022', 3, 'B', 3.00, 1),
    ('240001', 'IF031', 4, 'AB', 3.50, 1),
    ('240001', 'IF032', 4, 'A', 4.00, 1),
    ('240001', 'IF041', 5, 'B', 3.00, 1),
    ('240001', 'IF042', 5, 'A', 4.00, 1),

    ('240002', 'IF001', 1, 'D', 1.00, 0),
    ('240002', 'IF003', 1, 'B', 3.00, 1),
    ('240002', 'IF011', 2, 'A', 4.00, 1),
    ('240002', 'IF012', 2, 'B', 3.00, 1),
    ('240002', 'IF021', 3, 'B', 3.00, 1),
    ('240002', 'IF022', 3, 'BC', 2.50, 1),
    ('240002', 'IF031', 4, 'C', 2.00, 1),
    ('240002', 'IF032', 4, 'B', 3.00, 1),
    ('240002', 'IF041', 5, 'B', 3.00, 1),
    ('240002', 'IF042', 5, 'B', 3.00, 1),

    ('240003', 'IF001', 1, 'A', 4.00, 1),
    ('240003', 'IF003', 1, 'C', 2.00, 1),
    ('240003', 'IF011', 2, 'E', 0.00, 0),
    ('240003', 'IF012', 2, 'B', 3.00, 1),
    ('240003', 'IF021', 3, 'AB', 3.50, 1),
    ('240003', 'IF022', 3, 'B', 3.00, 1),
    ('240003', 'IF031', 4, 'B', 3.00, 1),
    ('240003', 'IF032', 4, 'AB', 3.50, 1),
    ('240003', 'IF041', 5, 'C', 2.00, 1),
    ('240003', 'IF042', 5, 'B', 3.00, 1),

    ('240004', 'IF001', 1, 'B', 3.00, 1),
    ('240004', 'IF003', 1, 'A', 4.00, 1),
    ('240004', 'IF011', 2, 'B', 3.00, 1),
    ('240004', 'IF012', 2, 'AB', 3.50, 1),
    ('240004', 'IF021', 3, 'A', 4.00, 1),
    ('240004', 'IF022', 3, 'A', 4.00, 1),
    ('240004', 'IF031', 4, 'A', 4.00, 1),
    ('240004', 'IF032', 4, 'B', 3.00, 1),
    ('240004', 'IF041', 5, 'AB', 3.50, 1),
    ('240004', 'IF042', 5, 'A', 4.00, 1),

    ('240005', 'IF001', 1, 'C', 2.00, 1),
    ('240005', 'IF003', 1, 'BC', 2.50, 1),
    ('240005', 'IF011', 2, 'D', 1.00, 0),
    ('240005', 'IF012', 2, 'B', 3.00, 1),
    ('240005', 'IF021', 3, 'BC', 2.50, 1),
    ('240005', 'IF022', 3, 'C', 2.00, 1),
    ('240005', 'IF031', 4, 'C', 2.00, 1),
    ('240005', 'IF032', 4, 'B', 3.00, 1),
    ('240005', 'IF041', 5, 'C', 2.00, 1),
    ('240005', 'IF042', 5, 'BC', 2.50, 1),

    ('240006', 'IF001', 1, 'AB', 3.50, 1),
    ('240006', 'IF003', 1, 'A', 4.00, 1),
    ('240006', 'IF011', 2, 'B', 3.00, 1),
    ('240006', 'IF012', 2, 'A', 4.00, 1),
    ('240006', 'IF021', 3, 'A', 4.00, 1),
    ('240006', 'IF022', 3, 'AB', 3.50, 1),
    ('240006', 'IF031', 4, 'B', 3.00, 1),
    ('240006', 'IF032', 4, 'A', 4.00, 1),
    ('240006', 'IF041', 5, 'A', 4.00, 1),
    ('240006', 'IF042', 5, 'AB', 3.50, 1)
ON DUPLICATE KEY UPDATE
    nilai_huruf = VALUES(nilai_huruf),
    bobot = VALUES(bobot),
    lulus = VALUES(lulus);

INSERT INTO users
    (username, password_hash, role, nim, dosen_wali_id, is_active)
VALUES
    ('mhs240001', '$2a$12$.VkQHbXv5jmvsa2S7EAwne5PRYdMNhbm5eq/BMr/Y5nbfcWAdpoce', 'Mahasiswa', '240001', NULL, 1),
    ('mhs240002', '$2a$12$.VkQHbXv5jmvsa2S7EAwne5PRYdMNhbm5eq/BMr/Y5nbfcWAdpoce', 'Mahasiswa', '240002', NULL, 1),
    ('mhs240003', '$2a$12$.VkQHbXv5jmvsa2S7EAwne5PRYdMNhbm5eq/BMr/Y5nbfcWAdpoce', 'Mahasiswa', '240003', NULL, 1),
    ('mhs240004', '$2a$12$.VkQHbXv5jmvsa2S7EAwne5PRYdMNhbm5eq/BMr/Y5nbfcWAdpoce', 'Mahasiswa', '240004', NULL, 1),
    ('mhs240005', '$2a$12$.VkQHbXv5jmvsa2S7EAwne5PRYdMNhbm5eq/BMr/Y5nbfcWAdpoce', 'Mahasiswa', '240005', NULL, 1),
    ('mhs240006', '$2a$12$.VkQHbXv5jmvsa2S7EAwne5PRYdMNhbm5eq/BMr/Y5nbfcWAdpoce', 'Mahasiswa', '240006', NULL, 1),
    ('dosen01', '$2a$12$.VkQHbXv5jmvsa2S7EAwne5PRYdMNhbm5eq/BMr/Y5nbfcWAdpoce', 'Dosen Wali', NULL, 1, 1),
    ('dosen02', '$2a$12$.VkQHbXv5jmvsa2S7EAwne5PRYdMNhbm5eq/BMr/Y5nbfcWAdpoce', 'Dosen Wali', NULL, 2, 1),
    ('admin01', '$2a$12$.VkQHbXv5jmvsa2S7EAwne5PRYdMNhbm5eq/BMr/Y5nbfcWAdpoce', 'Admin Prodi', NULL, NULL, 1),
    ('kaprodi01', '$2a$12$.VkQHbXv5jmvsa2S7EAwne5PRYdMNhbm5eq/BMr/Y5nbfcWAdpoce', 'Kaprodi', NULL, NULL, 1)
ON DUPLICATE KEY UPDATE
    password_hash = VALUES(password_hash),
    role = VALUES(role),
    nim = VALUES(nim),
    dosen_wali_id = VALUES(dosen_wali_id),
    is_active = VALUES(is_active);

-- Sinkronisasi ulang kelas.terisi
UPDATE kelas SET terisi = 0;

UPDATE kelas k
JOIN (
    SELECT kd.kelas_id, COUNT(*) AS jumlah_terisi
    FROM krs_detail kd
    JOIN krs kr ON kr.id = kd.krs_id
    WHERE kd.status = 'Terdaftar'
      AND kd.status_persetujuan = 'Final'
      AND kr.status = 'Disetujui'
    GROUP BY kd.kelas_id
) h ON h.kelas_id = k.id
SET k.terisi = h.jumlah_terisi;

COMMIT;