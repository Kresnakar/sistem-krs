package daftartunggu

import (
	"context"
	"errors"
	"testing"
)

type fakeValidator struct {
	layak  bool
	alasan string
	err    error
}

func (f fakeValidator) EvaluasiUntukDaftarTunggu(
	context.Context,
	string,
	int,
) (bool, string, error) {
	return f.layak, f.alasan, f.err
}

func TestKapasitasKursiTersedia(t *testing.T) {
	cases := []struct {
		nama      string
		kapasitas KapasitasKelas
		want      int
	}{
		{"kursi tersedia", KapasitasKelas{Kuota: 10, Terisi: 3, Ditahan: 2}, 5},
		{"penuh", KapasitasKelas{Kuota: 5, Terisi: 5}, 0},
		{"kelebihan terisi", KapasitasKelas{Kuota: 5, Terisi: 6}, 0},
		{"ditahan melebihi kuota", KapasitasKelas{Kuota: 5, Terisi: 2, Ditahan: 5}, 0},
	}

	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			if got := tc.kapasitas.KursiTersedia(); got != tc.want {
				t.Fatalf("KursiTersedia() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestServiceValidasiInput(t *testing.T) {
	ctx := context.Background()
	svc := &Service{repo: &Repository{}, validator: fakeValidator{}}

	if _, err := svc.DaftarSaya(ctx, "  "); !errors.Is(err, ErrNIMTidakValid) {
		t.Fatalf("DaftarSaya(nim kosong) = %v, want %v", err, ErrNIMTidakValid)
	}

	if _, err := svc.DaftarKelas(ctx, 0); !errors.Is(err, ErrKelasIDTidakValid) {
		t.Fatalf("DaftarKelas(0) = %v, want %v", err, ErrKelasIDTidakValid)
	}

	if _, err := svc.MasukAntrean(ctx, "", 1); !errors.Is(err, ErrNIMTidakValid) {
		t.Fatalf("MasukAntrean(nim kosong) = %v, want %v", err, ErrNIMTidakValid)
	}

	if _, err := svc.MasukAntrean(ctx, "240001", 0); !errors.Is(err, ErrKelasIDTidakValid) {
		t.Fatalf("MasukAntrean(kelas 0) = %v, want %v", err, ErrKelasIDTidakValid)
	}

	if _, err := svc.PromosikanAntrean(ctx, 0); !errors.Is(err, ErrKelasIDTidakValid) {
		t.Fatalf("PromosikanAntrean(0) = %v, want %v", err, ErrKelasIDTidakValid)
	}

	if err := svc.KonfirmasiTawaran(ctx, "240001", 1, "aksi-salah"); !errors.Is(err, ErrAksiKonfirmasiTidakValid) {
		t.Fatalf("KonfirmasiTawaran(aksi salah) = %v, want %v", err, ErrAksiKonfirmasiTidakValid)
	}
}

func TestValidatorAdapterTanpaDependensi(t *testing.T) {
	layak, _, err := (&KRSValidatorAdapter{}).EvaluasiUntukDaftarTunggu(context.Background(), "240001", 1)
	if err == nil {
		t.Fatal("EvaluasiUntukDaftarTunggu tanpa database seharusnya error")
	}
	if layak {
		t.Fatal("mahasiswa tidak boleh dinyatakan layak saat validator tidak tersedia")
	}
}
