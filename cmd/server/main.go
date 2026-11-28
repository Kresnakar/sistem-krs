package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/joho/godotenv"
	"github.com/kresnakar/sistem-krs/internal/auth"
	"github.com/kresnakar/sistem-krs/internal/daftartunggu"
	"github.com/kresnakar/sistem-krs/internal/database"
	"github.com/kresnakar/sistem-krs/internal/kelas"
	"github.com/kresnakar/sistem-krs/internal/kesetaraan"
	"github.com/kresnakar/sistem-krs/internal/krs"
	"github.com/kresnakar/sistem-krs/internal/matakuliah"
	"github.com/kresnakar/sistem-krs/internal/nilai"
	"github.com/kresnakar/sistem-krs/internal/prasyarat"
	"github.com/kresnakar/sistem-krs/internal/rekap"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Peringatan: file .env tidak ditemukan")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := database.Connect(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Inisialisasi session
	store, err := auth.NewSessionStore()
	if err != nil {
		log.Fatal("Gagal menginisialisasi session: ", err)
	}

	// Router khusus modul administrasi
	adminMux := http.NewServeMux()

	// 1. Modul Mata Kuliah
	mkRepo := matakuliah.NewRepository(db)
	mkHandler := matakuliah.NewHandler(mkRepo)
	mkHandler.RegisterRoutes(adminMux)

	// 2. Modul Kesetaraan Kurikulum
	ksRepo := kesetaraan.NewRepository(db)
	ksHandler := kesetaraan.NewHandler(ksRepo)
	ksHandler.RegisterRoutes(adminMux)

	// 3. Modul Prasyarat
	psRepo := prasyarat.NewRepository(db)
	psService := prasyarat.NewService(psRepo, ksRepo)
	psHandler := prasyarat.NewHandler(psService, psRepo)
	psHandler.RegisterRoutes(adminMux)

	// 4. Modul Kelas Paralel
	kelasRepo := kelas.NewRepository(db)
	kelasService := kelas.NewService(kelasRepo)
	kelasHandler := kelas.NewHandler(kelasService)
	kelasHandler.RegisterRoutes(adminMux)

	// 5. Modul Nilai Mahasiswa
	nilaiRepo := nilai.NewRepository(db)
	nilaiService := nilai.NewService(nilaiRepo)
	nilaiHandler := nilai.NewHandler(nilaiService)
	nilaiHandler.RegisterRoutes(adminMux)

	// Router utama
	rootMux := http.NewServeMux()

	// Login dan logout
	rootMux.HandleFunc("/login", auth.LoginHandler(db, store))
	rootMux.HandleFunc("/logout", auth.LogoutHandler(store))

	// Dashboard Admin Prodi
	adminPage := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/index.html")
	})

	rootMux.Handle(
		"/admin",
		auth.RequireAuth(store)(
			auth.RequireRole(store, "Admin Prodi")(adminPage),
		),
	)

	// API modul hanya untuk Admin Prodi
	rootMux.Handle(
		"/api/",
		auth.RequireAuth(store)(
			auth.RequireRole(store, "Admin Prodi")(adminMux),
		),
	)

	// Dashboard role lain sementara belum tersedia
	placeholder := func(role string) http.Handler {
		return auth.RequireAuth(store)(
			auth.RequireRole(store, role)(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					http.Error(
						w,
						"Dashboard "+role+" belum dibuat",
						http.StatusNotImplemented,
					)
				}),
			),
		)
	}

	// Kaprodi (hak baca) langsung diarahkan ke halaman rekap.
	// placeholder() tetap dipertahankan agar kode anggota lain tidak berubah.
	_ = placeholder
	rootMux.Handle(
		"/kaprodi",
		auth.RequireAuth(store)(
			auth.RequireRole(store, "Kaprodi")(
				http.RedirectHandler("/rekap", http.StatusSeeOther),
			),
		),
	)

	// Halaman dashboard Mahasiswa dan Dosen Wali.
	mahasiswaPage := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/mahasiswa.html")
	})
	rootMux.Handle(
		"/mahasiswa",
		auth.RequireAuth(store)(
			auth.RequireRole(store, "Mahasiswa")(mahasiswaPage),
		),
	)

	dosenPage := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/dosen.html")
	})
	rootMux.Handle(
		"/dosen",
		auth.RequireAuth(store)(
			auth.RequireRole(store, "Dosen Wali")(dosenPage),
		),
	)

	// Modul Rekap: rekap kelas, peserta, daftar tunggu, permintaan, status KRS,
	// beserta ekspor CSV/XLSX/PDF. Hanya baca; dapat diakses Admin Prodi dan Kaprodi.
	rekapHandler := rekap.NewHandler(rekap.NewService(rekap.NewRepository(db)))
	rekapMux := http.NewServeMux()
	rekapHandler.RegisterRoutes(rekapMux)
	rootMux.Handle(
		"/api/rekap/",
		auth.RequireAuth(store)(
			auth.RequireRole(store, "Admin Prodi", "Kaprodi")(rekapMux),
		),
	)

	// // Halaman memakai html/template (layout, header, sidebar, content, footer).
	// halamanIta, err := halaman.Muat("web/templates", "rekap")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// rekapPage := halamanIta.Handler("rekap", halaman.Data{Judul: "Rekap KRS"})
	// rootMux.Handle(
	// 	"/rekap",
	// 	auth.RequireAuth(store)(
	// 		auth.RequireRole(store, "Admin Prodi", "Kaprodi")(rekapPage),
	// 	),
	// )

	// 6. Modul KRS (dari feature/krs) — didaftarkan ke rootMux
	krsRepo := krs.NewRepository(db)
	krsService := krs.NewService(krsRepo)
	krsHandler := krs.NewHandler(krsService, store)

	// 7. Modul Daftar Tunggu
	daftartungguRepo := daftartunggu.NewRepository(db)
	validator := daftartunggu.NewKRSValidatorAdapter(db, krsService, ksRepo)
	daftartungguService := daftartunggu.NewService(daftartungguRepo, validator)
	// Proses otomatis untuk menghapus tawaran daftar tunggu yang sudah melewati batas waktu.
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()

		for {
			ctx, cancel := context.WithTimeout(
				context.Background(),
				30*time.Second,
			)

			err := daftartungguService.ProsesAntreanBerbatasWaktu(ctx)
			if err != nil {
				log.Printf(
					"Gagal memproses batas waktu daftar tunggu: %v",
					err,
				)
			}

			cancel()

			<-ticker.C
		}
	}()
	daftartungguHandler := daftartunggu.NewHandler(daftartungguService, store)

	krsMux := http.NewServeMux()
	krsHandler.RegisterRoutes(krsMux)

	rootMux.Handle(
		"/api/krs/",
		auth.RequireAuth(store)(
			auth.RequireRole(store, "Mahasiswa")(krsMux),
		),
	)

	// Pemisahan hak akses modul KRS per role.
	krsAdminMux := http.NewServeMux()
	krs.NewPeriodeHandler(krsService).RegisterRoutes(krsAdminMux)
	rootMux.Handle(
		"/api/krs/admin/",
		auth.RequireAuth(store)(
			auth.RequireRole(store, "Admin Prodi")(krsAdminMux),
		),
	)

	krsDosenMux := http.NewServeMux()
	krs.NewDosenHandler(krsService, store).RegisterRoutes(krsDosenMux)
	// Validasi ulang, persetujuan massal, dan keputusan perubahan KRS.
	krs.NewDosenKeputusanHandler(krsService, store).RegisterRoutes(krsDosenMux)
	rootMux.Handle(
		"/api/krs/dosen/",
		auth.RequireAuth(store)(
			auth.RequireRole(store, "Dosen Wali")(krsDosenMux),
		),
	)

	krsMahasiswaMux := http.NewServeMux()
	krs.NewMahasiswaHandler(krsService, store).RegisterRoutes(krsMahasiswaMux)

	daftartungguHandler.RegisterRoutes(krsMahasiswaMux)

	rootMux.Handle(
		"/api/krs/mahasiswa/",
		auth.RequireAuth(store)(
			auth.RequireRole(store, "Mahasiswa")(krsMahasiswaMux),
		),
	)

	// Halaman utama
	rootMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})

	log.Println("================================")
	log.Println("SISTEM KRS - Server berjalan di http://localhost:8081")
	log.Println("================================")

	if err := http.ListenAndServe(":8081", rootMux); err != nil {
		log.Fatal(err)
	}
}
