package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/joho/godotenv"
	"github.com/kresnakar/sistem-krs/internal/auth"
	"github.com/kresnakar/sistem-krs/internal/daftartunggu"
	"github.com/kresnakar/sistem-krs/internal/database"
	"github.com/kresnakar/sistem-krs/internal/halaman"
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
	loginHalaman, err := halaman.Muat("templates", "login")
	if err != nil {
		log.Fatal(err)
	}
	rootMux.HandleFunc("/login", auth.LoginHandler(db, store, loginHalaman))
	rootMux.HandleFunc("/logout", auth.LogoutHandler(store))

	// Modul KRS (dibutakan untuk data dashboard Admin Prodi).
	krsRepo := krs.NewRepository(db)
	krsService := krs.NewService(krsRepo)

	// Dashboard Admin Prodi
	adminHalaman, err := halaman.Muat("templates", "index")
	if err != nil {
		log.Fatal(err)
	}
	adminPage := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data := halaman.Data{Judul: "Sistem KRS - Modul Kurikulum & Prasyarat"}

		// Populasi data awal untuk render server-side (html/template).
		if mk, err := mkRepo.GetAll(r.Context()); err == nil {
			b, mErr := json.Marshal(mk)
			if mErr == nil {
				_ = json.Unmarshal(b, &data.MataKuliah)
			}
		}
		if ks, err := ksRepo.GetAll(r.Context()); err == nil {
			b, mErr := json.Marshal(ks)
			if mErr == nil {
				_ = json.Unmarshal(b, &data.Kesetaraan)
			}
		}
		if sem, err := krsService.DaftarSemester(r.Context()); err == nil {
			b, mErr := json.Marshal(sem)
			if mErr == nil {
				_ = json.Unmarshal(b, &data.Semester)
			}
		}
		if per, err := krsService.DaftarPeriode(r.Context()); err == nil {
			b, mErr := json.Marshal(per)
			if mErr == nil {
				_ = json.Unmarshal(b, &data.Periode)
			}
		}

		if err := adminHalaman.Render(w, r, "index", data); err != nil {
			http.Error(w, "Gagal menampilkan halaman", http.StatusInternalServerError)
		}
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

	// Halaman dashboard Mahasiswa.
	mahasiswaHalaman, err := halaman.Muat("templates", "mahasiswa")
	if err != nil {
		log.Fatal(err)
	}
	mahasiswaPage := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		data := halaman.Data{Judul: "Dashboard Mahasiswa — Sistem KRS"}
		data.KRS = map[string]any{}
		data.Kelas = []map[string]any{}

		if session, err := store.Get(r, auth.SessionName); err == nil {
			if nim, ok := session.Values["nim"].(string); ok {
				semester, _, err := krsService.AmbilSemesterAktif(ctx)
				if err == nil && semester != nil && semester.ID > 0 {
					kelasList, err := krsService.DaftarKelas(ctx, semester.ID)
					if err == nil {
						b, mErr := json.Marshal(kelasList)
						if mErr == nil {
							_ = json.Unmarshal(b, &data.Kelas)
						}
					}

					krsLengkap, err := krsService.AmbilKRSLengkap(ctx, nim, semester.ID)
					if err == nil && krsLengkap != nil {
						b, mErr := json.Marshal(krsLengkap)
						if mErr == nil {
							_ = json.Unmarshal(b, &data.KRS)
						}
					}
				}
			}
		}

		if err := mahasiswaHalaman.Render(w, r, "mahasiswa", data); err != nil {
			http.Error(w, "Gagal menampilkan halaman", http.StatusInternalServerError)
			return
		}
	})
	rootMux.Handle(
		"/mahasiswa",
		auth.RequireAuth(store)(
			auth.RequireRole(store, "Mahasiswa")(mahasiswaPage),
		),
	)

	dosenHalaman, err := halaman.Muat("templates", "dosen")
	if err != nil {
		log.Fatal(err)
	}
	dosenPage := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		data := halaman.Data{Judul: "Dashboard Dosen Wali — Sistem KRS"}
		data.DaftarKRS = []map[string]any{}

		if session, err := store.Get(r, auth.SessionName); err == nil {
			if raw, ok := session.Values["dosen_wali_id"]; ok {
				if dosenWaliID, ok := raw.(int64); ok && dosenWaliID > 0 {
					krsList, err := krsService.DaftarKRSDosen(ctx, int(dosenWaliID))
					if err == nil {
						b, mErr := json.Marshal(krsList)
						if mErr == nil {
							_ = json.Unmarshal(b, &data.DaftarKRS)
						}
					}
				}
			}
		}

		if err := dosenHalaman.Render(w, r, "dosen", data); err != nil {
			http.Error(w, "Gagal menampilkan halaman", http.StatusInternalServerError)
			return
		}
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
	// halamanIta, err := halaman.Muat("templates", "rekap")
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
