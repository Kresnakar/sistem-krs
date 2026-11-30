package prasyarat

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/kresnakar/sistem-krs/internal/kesetaraan"
)

var ErrPrasyaratDuplikat = errors.New("prasyarat duplikat")

type Service struct {
	repo   *Repository
	ksRepo *kesetaraan.Repository
}

func NewService(repo *Repository, ksRepo *kesetaraan.Repository) *Service {
	return &Service{
		repo:   repo,
		ksRepo: ksRepo,
	}
}

// TambahPrasyarat menambahkan satu aturan prasyarat datar: kode_mk membutuhkan
// kode_mk_syarat dengan nilai_minimal. Tidak ada struktur pohon AND/OR/LEAF.
func (s *Service) TambahPrasyarat(ctx context.Context, req Prasaratan) (*Prasaratan, error) {
	req.KodeMK = strings.TrimSpace(req.KodeMK)
	if req.KodeMK == "" {
		return nil, errors.New("kode_mk wajib diisi")
	}

	syarat := ""
	if req.KodeMKSyarat != nil {
		syarat = strings.TrimSpace(*req.KodeMKSyarat)
	}
	if syarat == "" {
		return nil, errors.New("kode_mk_syarat wajib diisi")
	}
	req.KodeMKSyarat = &syarat

	if _, err := s.repo.CekPrasyaratAda(ctx, req.KodeMK, syarat); err != nil {
		return nil, err
	}
	if ada, _ := s.repo.CekPrasyaratAda(ctx, req.KodeMK, syarat); ada {
		return nil, fmt.Errorf("%w: %s -> %s", ErrPrasyaratDuplikat, req.KodeMK, syarat)
	}

	nilaiMin := "C"
	if req.NilaiMinimal != nil && strings.TrimSpace(*req.NilaiMinimal) != "" {
		nilaiMin = strings.ToUpper(strings.TrimSpace(*req.NilaiMinimal))
	}
	req.NilaiMinimal = &nilaiMin

	id, err := s.repo.CreatePrasaratan(ctx, req)
	if err != nil {
		return nil, err
	}
	req.ID = id
	return &req, nil
}

// Evaluasi memeriksa apakah mahasiswa (nim) memenuhi semua prasyarat langsung
// untuk mengambil kode_mk. Semua prasyarat harus terpenuhi (AND implisit).
// Kesetaraan kurikulum tetap dihitung agar nilai matkul setara tetap valid.
func (s *Service) Evaluasi(ctx context.Context, nim, kodeMK string) (*HasilEvaluasiPrasyarat, error) {
	daftar, err := s.repo.GetPrasyaratByKodeMK(ctx, kodeMK)
	if err != nil {
		return nil, err
	}

	if len(daftar) == 0 {
		return &HasilEvaluasiPrasyarat{
			NIM:       nim,
			KodeMK:    kodeMK,
			Memenuhi:  true,
			Ringkasan: "Mata kuliah tidak memiliki prasyarat",
		}, nil
	}

	skala, err := s.repo.GetSkalaNilai(ctx)
	if err != nil {
		return nil, err
	}

	riwayat, err := s.repo.GetRiwayatNilai(ctx, nim)
	if err != nil {
		return nil, err
	}

	detail := []PrasaratanHasil{}
	memenuhiSemua := true

	for _, p := range daftar {
		syaratMK := ""
		if p.KodeMKSyarat != nil {
			syaratMK = *p.KodeMKSyarat
		}
		nilaiMin := "C"
		if p.NilaiMinimal != nil && *p.NilaiMinimal != "" {
			nilaiMin = *p.NilaiMinimal
		}
		bobotMin := skala[nilaiMin]

		// Cari semua kode matkul yang setara dengan syaratMK (termasuk itu sendiri).
		daftarSetara, _ := s.ksRepo.GetSetaraCodes(ctx, syaratMK)
		if len(daftarSetara) == 0 {
			daftarSetara = []string{syaratMK}
		}

		var nilaiTerbaik *NilaiMahasiswa
		for _, kodeCek := range daftarSetara {
			if nm, ada := riwayat[kodeCek]; ada {
				if nilaiTerbaik == nil || nm.Bobot > nilaiTerbaik.Bobot {
					copyNM := nm
					nilaiTerbaik = &copyNM
				}
			}
		}

		if nilaiTerbaik == nil {
			memenuhiSemua = false
			detail = append(detail, PrasaratanHasil{
				KodeMKSyarat: syaratMK,
				NilaiMinimal: nilaiMin,
				Terpenuhi:    false,
				Keterangan:   fmt.Sprintf("Belum pernah lulus %s (nilai minimal %s)", syaratMK, nilaiMin),
			})
			continue
		}

		infoSetara := nilaiTerbaik.KodeMK
		if nilaiTerbaik.KodeMK != syaratMK {
			infoSetara = fmt.Sprintf("%s setara %s", nilaiTerbaik.KodeMK, syaratMK)
		}

		terpenuhi := nilaiTerbaik.Bobot >= bobotMin
		if !terpenuhi {
			memenuhiSemua = false
		}

		statusTeks := "Memenuhi"
		if !terpenuhi {
			statusTeks = "Tidak memenuhi"
		}

		detail = append(detail, PrasaratanHasil{
			KodeMKSyarat: syaratMK,
			NilaiMinimal: nilaiMin,
			Terpenuhi:    terpenuhi,
			Keterangan: fmt.Sprintf("%s (%s): nilai %s (bobot %.2f, minimal %s/%.2f)",
				statusTeks, infoSetara, nilaiTerbaik.NilaiHuruf, nilaiTerbaik.Bobot, nilaiMin, bobotMin),
		})
	}

	ringkasan := fmt.Sprintf("Mahasiswa %s MEMENUHI prasyarat untuk mengambil %s", nim, kodeMK)
	if !memenuhiSemua {
		ringkasan = fmt.Sprintf("Mahasiswa %s BELUM MEMENUHI prasyarat untuk mengambil %s", nim, kodeMK)
	}

	return &HasilEvaluasiPrasyarat{
		NIM:       nim,
		KodeMK:    kodeMK,
		Memenuhi:  memenuhiSemua,
		Ringkasan: ringkasan,
		Detail:    detail,
	}, nil
}
