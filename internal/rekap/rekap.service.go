package rekap

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

var ErrFilterTidakValid = errors.New("filter tidak valid")

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func cetakPada() string {
	return time.Now().Format("2006-01-02 15:04")
}

// Opsi: isi dropdown filter untuk semester yang dipilih (atau semester aktif).
func (s *Service) Opsi(ctx context.Context, semesterID int) (map[string]any, error) {
	sem, err := s.repo.ResolveSemester(ctx, semesterID)
	if err != nil {
		return nil, err
	}
	data, err := s.repo.Opsi(ctx, sem.ID)
	if err != nil {
		return nil, err
	}
	data["semester_dipilih"] = sem.ID
	return data, nil
}

// TabelKelas: rekap per kelas (F-REK-01, F-REK-03).
func (s *Service) TabelKelas(ctx context.Context, f FilterKelas) (*Tabel, error) {
	if f.Ketersediaan != "" && f.Ketersediaan != "penuh" && f.Ketersediaan != "tersedia" {
		return nil, ErrFilterTidakValid
	}
	sem, err := s.repo.ResolveSemester(ctx, f.SemesterID)
	if err != nil {
		return nil, err
	}

	list, err := s.repo.ListKelas(ctx, sem.ID, f)
	if err != nil {
		return nil, err
	}

	t := &Tabel{
		Judul: "Rekap Kelas - " + sem.Label,
		Kolom: []string{
			"ID Kelas", "Kode MK", "Mata Kuliah", "Kurikulum", "SKS", "Kelas",
			"Dosen Pengampu", "Jadwal", "Kuota", "Peserta", "Kursi Ditahan",
			"Antrean", "Sisa Kuota", "Status Kelas", "Ketersediaan",
		},
		Baris: make([][]any, 0, len(list)),
		Meta: map[string]any{
			"semester_id": sem.ID,
			"semester":    sem.Label,
			"total_kelas": len(list),
			"dicetak":     cetakPada(),
		},
	}
	var tidakSinkron []string
	for _, k := range list {
		if k.Terisi != k.Peserta {
			tidakSinkron = append(tidakSinkron, fmt.Sprintf("%s kelas %s: penghitung kuota %d, peserta terdaftar %d",
				k.KodeMK, k.KodeParalel, k.Terisi, k.Peserta))
		}
		t.Baris = append(t.Baris, []any{
			k.ID, k.KodeMK, k.NamaMK, k.Kurikulum, k.SKS, k.KodeParalel,
			k.Dosen, k.Jadwal, k.Kuota, k.Peserta, k.Ditahan, k.Antrean,
			k.Sisa, k.StatusKelas, k.Ketersediaan,
		})
	}
	if len(tidakSinkron) > 0 {
		t.Meta["peringatan_sinkron"] = tidakSinkron
	}
	return t, nil
}

// TabelPeserta: daftar peserta satu kelas (F-REK-02).
func (s *Service) TabelPeserta(ctx context.Context, kelasID int) (*Tabel, error) {
	kelas, semester, err := s.repo.GetKelas(ctx, kelasID)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.ListPeserta(ctx, kelasID)
	if err != nil {
		return nil, err
	}

	t := &Tabel{
		Judul: "Peserta " + kelas.KodeMK + " " + kelas.NamaMK + " kelas " + kelas.KodeParalel + " - " + semester,
		Kolom: []string{"No", "NIM", "Nama", "Angkatan", "Status KRS"},
		Baris: make([][]any, 0, len(list)),
		Meta: map[string]any{
			"kelas_id":       kelas.ID,
			"kuota":          kelas.Kuota,
			"jumlah_peserta": len(list),
			"dicetak":        cetakPada(),
		},
	}
	for i, p := range list {
		t.Baris = append(t.Baris, []any{i + 1, p.NIM, p.Nama, p.Angkatan, p.StatusKRS})
	}
	return t, nil
}

// TabelDaftarTunggu: antrean satu kelas, berurutan FIFO (F-REK-02).
func (s *Service) TabelDaftarTunggu(ctx context.Context, kelasID int, semua bool) (*Tabel, error) {
	kelas, semester, err := s.repo.GetKelas(ctx, kelasID)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.ListDaftarTunggu(ctx, kelasID, semua)
	if err != nil {
		return nil, err
	}

	t := &Tabel{
		Judul: "Daftar Tunggu " + kelas.KodeMK + " " + kelas.NamaMK + " kelas " + kelas.KodeParalel + " - " + semester,
		Kolom: []string{"Posisi", "NIM", "Nama", "Waktu Masuk", "Status", "Alasan Dilewati", "Batas Konfirmasi"},
		Baris: make([][]any, 0, len(list)),
		Meta: map[string]any{
			"kelas_id":     kelas.ID,
			"jumlah":       len(list),
			"semua_status": semua,
			"dicetak":      cetakPada(),
		},
	}

	posisi := 0
	for _, a := range list {
		pos := any("-")
		// Hanya yang masih mengantre yang punya nomor posisi.
		if a.Status == "Menunggu" || a.Status == "Dilewati" {
			posisi++
			pos = posisi
		}
		t.Baris = append(t.Baris, []any{
			pos, a.NIM, a.Nama, a.WaktuDaftar, a.Status, a.AlasanDilewati, a.BatasKonfirmasi,
		})
	}
	return t, nil
}

// TabelPermintaan: rekap permintaan per mata kuliah untuk membantu keputusan
// membuka kelas paralel tambahan (F-REK-05).
//
// Aturan indikator (ditulis juga di Meta agar transparan):
//   - Total permintaan = peserta + antrean + kursi ditahan.
//   - Total permintaan > total kuota semua kelas paralel -> "Pertimbangkan kelas paralel tambahan".
//   - Ada antrean tetapi total permintaan <= total kuota -> "Antrean di kelas penuh, kelas paralel lain masih ada sisa".
//   - Selain itu -> "Kapasitas cukup".
func (s *Service) TabelPermintaan(ctx context.Context, semesterID int) (*Tabel, error) {
	sem, err := s.repo.ResolveSemester(ctx, semesterID)
	if err != nil {
		return nil, err
	}
	kelas, err := s.repo.ListKelas(ctx, sem.ID, FilterKelas{})
	if err != nil {
		return nil, err
	}

	type agregat struct {
		kode, nama, kurikulum                      string
		jmlKelas, kuota, peserta, antrean, ditahan int
	}
	byMK := map[string]*agregat{}
	for _, k := range kelas {
		if k.StatusKelas == "Dibatalkan" {
			continue
		}
		a := byMK[k.KodeMK]
		if a == nil {
			a = &agregat{kode: k.KodeMK, nama: k.NamaMK, kurikulum: k.Kurikulum}
			byMK[k.KodeMK] = a
		}
		a.jmlKelas++
		a.kuota += k.Kuota
		terisi := k.Peserta
		if k.Terisi > terisi {
			terisi = k.Terisi // sama seperti rekap kelas: ikuti penghitung kuota pendaftaran
		}
		a.peserta += terisi
		a.antrean += k.Antrean
		a.ditahan += k.Ditahan
	}

	list := make([]*agregat, 0, len(byMK))
	for _, a := range byMK {
		list = append(list, a)
	}
	// Mata kuliah dengan antrean terbanyak tampil paling atas.
	sort.Slice(list, func(i, j int) bool {
		if list[i].antrean != list[j].antrean {
			return list[i].antrean > list[j].antrean
		}
		return list[i].kode < list[j].kode
	})

	t := &Tabel{
		Judul: "Rekap Permintaan Kelas - " + sem.Label,
		Kolom: []string{
			"Kode MK", "Mata Kuliah", "Kurikulum", "Jumlah Kelas", "Total Kuota",
			"Peserta", "Antrean", "Kursi Ditahan", "Total Permintaan", "Selisih vs Kuota", "Indikator",
		},
		Baris: make([][]any, 0, len(list)),
		Meta: map[string]any{
			"semester_id": sem.ID,
			"semester":    sem.Label,
			"dicetak":     cetakPada(),
			"aturan_indikator": "Total permintaan = peserta + antrean + kursi ditahan. " +
				"Jika melebihi total kuota semua kelas paralel, dianjurkan mempertimbangkan kelas paralel tambahan.",
		},
	}
	for _, a := range list {
		total := a.peserta + a.antrean + a.ditahan
		selisih := total - a.kuota
		indikator := "Kapasitas cukup"
		switch {
		case total > a.kuota:
			indikator = "Pertimbangkan kelas paralel tambahan"
		case a.antrean > 0:
			indikator = "Antrean di kelas penuh, kelas paralel lain masih ada sisa"
		}
		t.Baris = append(t.Baris, []any{
			a.kode, a.nama, a.kurikulum, a.jmlKelas, a.kuota,
			a.peserta, a.antrean, a.ditahan, total, selisih, indikator,
		})
	}
	return t, nil
}

var statusKRSValid = map[string]string{
	"belum":       "Belum Mengisi",
	"draft":       "Draft",
	"diajukan":    "Diajukan",
	"disetujui":   "Disetujui",
	"ditolak":     "Ditolak",
	"kedaluwarsa": "Kedaluwarsa",
}

// TabelStatusKRS: pemantauan kemajuan KRS per mahasiswa dan per dosen wali (F-REK-07).
// Ringkasan per dosen wali dihitung dari seluruh mahasiswa (sebelum filter status).
func (s *Service) TabelStatusKRS(ctx context.Context, semesterID, dosenWaliID int, status string) (*Tabel, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	wantStatus := ""
	if status != "" {
		var ok bool
		wantStatus, ok = statusKRSValid[status]
		if !ok {
			return nil, ErrFilterTidakValid
		}
	}

	sem, err := s.repo.ResolveSemester(ctx, semesterID)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.ListStatusKRS(ctx, sem.ID, dosenWaliID)
	if err != nil {
		return nil, err
	}

	type hitung struct {
		DosenWali   string `json:"dosen_wali"`
		Total       int    `json:"total"`
		Belum       int    `json:"belum_mengisi"`
		Draft       int    `json:"draft"`
		Diajukan    int    `json:"diajukan"`
		Disetujui   int    `json:"disetujui"`
		Ditolak     int    `json:"ditolak"`
		Kedaluwarsa int    `json:"kedaluwarsa"`
	}
	ringkas := map[string]*hitung{}
	urutan := []string{}
	total := &hitung{DosenWali: "Semua"}

	for _, m := range list {
		h := ringkas[m.DosenWali]
		if h == nil {
			h = &hitung{DosenWali: m.DosenWali}
			ringkas[m.DosenWali] = h
			urutan = append(urutan, m.DosenWali)
		}
		for _, target := range []*hitung{h, total} {
			target.Total++
			switch m.Status {
			case "Belum Mengisi":
				target.Belum++
			case "Draft":
				target.Draft++
			case "Diajukan":
				target.Diajukan++
			case "Disetujui":
				target.Disetujui++
			case "Ditolak":
				target.Ditolak++
			case "Kedaluwarsa":
				target.Kedaluwarsa++
			}
		}
	}
	perDosen := make([]*hitung, 0, len(urutan))
	for _, nama := range urutan {
		perDosen = append(perDosen, ringkas[nama])
	}

	t := &Tabel{
		Judul: "Status KRS Mahasiswa - " + sem.Label,
		Kolom: []string{"NIM", "Nama", "Angkatan", "Dosen Wali", "Status KRS", "Total SKS", "Batas SKS", "Diajukan", "Disetujui"},
		Baris: [][]any{},
		Meta: map[string]any{
			"semester_id":     sem.ID,
			"semester":        sem.Label,
			"ringkasan_total": total,
			"ringkasan_dosen": perDosen,
			"aturan_kedaluwarsa": "Draft dianggap kedaluwarsa setelah masa pengisian KRS berakhir; " +
				"Diajukan dianggap kedaluwarsa setelah masa perubahan berakhir (belum ada jendela persetujuan dosen wali).",
			"dicetak": cetakPada(),
		},
	}
	for _, m := range list {
		if wantStatus != "" && m.Status != wantStatus {
			continue
		}
		t.Baris = append(t.Baris, []any{
			m.NIM, m.Nama, m.Angkatan, m.DosenWali, m.Status, m.TotalSKS, m.BatasSKS, m.Diajukan, m.Disetujui,
		})
	}
	return t, nil
}
