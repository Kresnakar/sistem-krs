package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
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
	"github.com/kresnakar/sistem-krs/internal/ui"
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

	store, err := auth.NewSessionStore()
	if err != nil {
		log.Fatal("Gagal menginisialisasi session: ", err)
	}

	app, err := ui.New("internal/ui/templates")
	if err != nil {
		log.Fatal("Gagal memuat template UI: ", err)
	}

	userDataFromSession := func(r *http.Request) map[string]any {
		session, err := store.Get(r, auth.SessionName)
		if err != nil {
			return nil
		}
		id, ok := auth.GetUserID(session)
		if !ok {
			return nil
		}
		role, _ := session.Values["role"].(string)
		username, _ := session.Values["username"].(string)
		nim, _ := session.Values["nim"].(string)

		rolePath := "admin"
		switch role {
		case "Mahasiswa":
			rolePath = "mahasiswa"
		case "Dosen Wali":
			rolePath = "dosen"
		case "Kaprodi":
			rolePath = "kaprodi"
		}

		return map[string]any{
			"id":          id,
			"username":    username,
			"role":        role,
			"nim":         nim,
			"role_path":   rolePath,
			"active_page": "dashboard",
		}
	}

	rootMux := http.NewServeMux()

	rootMux.HandleFunc("/login", auth.LoginHandler(db, store, app))
	rootMux.HandleFunc("/logout", auth.LogoutHandler(store))

	krsRepo := krs.NewRepository(db)
	krsService := krs.NewService(krsRepo)

	adminMux := http.NewServeMux()

	mkRepo := matakuliah.NewRepository(db)
	mkHandler := matakuliah.NewHandler(mkRepo)
	mkHandler.RegisterRoutes(adminMux)

	ksRepo := kesetaraan.NewRepository(db)
	ksHandler := kesetaraan.NewHandler(ksRepo)
	ksHandler.RegisterRoutes(adminMux)

	psRepo := prasyarat.NewRepository(db)
	psService := prasyarat.NewService(psRepo, ksRepo)
	psHandler := prasyarat.NewHandler(psService, psRepo)
	psHandler.RegisterRoutes(adminMux)

	kelasRepo := kelas.NewRepository(db)
	kelasService := kelas.NewService(kelasRepo)
	kelasHandler := kelas.NewHandler(kelasService)
	kelasHandler.RegisterRoutes(adminMux)

	nilaiRepo := nilai.NewRepository(db)
	nilaiService := nilai.NewService(nilaiRepo)
	nilaiHandler := nilai.NewHandler(nilaiService)
	nilaiHandler.RegisterRoutes(adminMux)

	rootMux.Handle("/admin", auth.RequireAuth(store)(auth.RequireRole(store, "Admin Prodi")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := userDataFromSession(r)
		data := ui.Data{Judul: "Dashboard Admin Prodi", User: user, Extra: map[string]any{}}

		if err := app.Render(w, "pages/dashboard_admin.html", data); err != nil {
			http.Error(w, "Gagal render halaman", http.StatusInternalServerError)
		}
	}))))

	rootMux.Handle("/kaprodi", auth.RequireAuth(store)(auth.RequireRole(store, "Kaprodi")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := userDataFromSession(r)
		data := ui.Data{Judul: "Dashboard Kaprodi", User: user, Extra: map[string]any{}}

		if err := app.Render(w, "pages/dashboard_kaprodi.html", data); err != nil {
			http.Error(w, "Gagal render halaman", http.StatusInternalServerError)
		}
	}))))

	rootMux.Handle("/mahasiswa", auth.RequireAuth(store)(auth.RequireRole(store, "Mahasiswa")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := userDataFromSession(r)
		nim, _ := user["nim"].(string)

		// Ambil angkatan dari tabel mahasiswa.
		var angkatan int
		err := db.QueryRowContext(r.Context(), `SELECT angkatan FROM mahasiswa WHERE nim = ?`, nim).Scan(&angkatan)
		if err != nil {
			angkatan = 0
		}

		// Ambil semua semester, urutkan dari terbaru.
		rows, err := db.QueryContext(r.Context(), `SELECT id, tahun_akademik, jenis, status_aktif FROM semester ORDER BY id ASC`)
		allSemesters := []map[string]any{}
		latestSemesterID := 0
		if err == nil {
			defer rows.Close()

			// Ambil periode KRS untuk setiap semester.
			periodeMap := make(map[int]map[string]string)
			prows, perr := db.QueryContext(r.Context(), `SELECT semester_id, mulai_krs, selesai_krs FROM periode_krs`)
			if perr == nil {
				defer prows.Close()
				for prows.Next() {
					var sid int
					var mulai, selesai sql.NullString
					if err := prows.Scan(&sid, &mulai, &selesai); err == nil {
						periodeMap[sid] = map[string]string{
							"mulai_krs":   mulai.String,
							"selesai_krs": selesai.String,
						}
					}
				}
			}

			for rows.Next() {
				var id int
				var tahun, jenis string
				var aktif int
				if err := rows.Scan(&id, &tahun, &jenis, &aktif); err == nil {
					// Ekstrak tahun mulai dari tahun_akademik (format: "2023/2024").
					var tahunMulai int
					fmt.Sscanf(tahun, "%d/", &tahunMulai)
					// Hanya tampilkan semester dari tahun angkatan ke atas.
					if angkatan == 0 || tahunMulai >= angkatan {
						allSemesters = append(allSemesters, map[string]any{
							"id":             id,
							"tahun_akademik": tahun,
							"jenis":          jenis,
							"status_aktif":   aktif == 1,
							"label":          tahun + " " + jenis,
							"tahun_mulai":    tahunMulai,
							"mulai_krs":      periodeMap[id]["mulai_krs"],
							"selesai_krs":    periodeMap[id]["selesai_krs"],
						})
					}
					if aktif == 1 {
						latestSemesterID = id
					}
				}
			}
		}
		// Jika tidak ada semester aktif, pakai semester terakhir agar halaman tetap bisa dipakai.
		if latestSemesterID == 0 && len(allSemesters) > 0 {
			latestSemesterID = allSemesters[len(allSemesters)-1]["id"].(int)
		}

		data := ui.Data{Judul: "Dashboard Mahasiswa", User: user, Extra: map[string]any{
			"semesters":       allSemesters,
			"latest_semester": latestSemesterID,
			"angkatan":        angkatan,
		}}

		if err := app.Render(w, "pages/dashboard_mahasiswa.html", data); err != nil {
			http.Error(w, "Gagal render halaman", http.StatusInternalServerError)
		}
	}))))

	rootMux.Handle("/dosen", auth.RequireAuth(store)(auth.RequireRole(store, "Dosen Wali")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := userDataFromSession(r)
		data := ui.Data{Judul: "Dashboard Dosen Wali", User: user, Extra: map[string]any{}}

		session, _ := store.Get(r, auth.SessionName)
		dosenID, _ := session.Values["dosen_wali_id"].(int64)

		if dosenID > 0 {
			if krsList, err := krsService.DaftarKRSDosen(r.Context(), int(dosenID)); err == nil {
				data.Extra["daftar_krs"] = krsList
			}
		}

		if err := app.Render(w, "pages/dashboard_dosen.html", data); err != nil {
			http.Error(w, "Gagal render halaman", http.StatusInternalServerError)
		}
	}))))

	rootMux.Handle("/api/", auth.RequireAuth(store)(auth.RequireRole(store, "Admin Prodi")(adminMux)))

	rekapHandler := rekap.NewHandler(rekap.NewService(rekap.NewRepository(db)))
	rekapMux := http.NewServeMux()
	rekapHandler.RegisterRoutes(rekapMux)
	rootMux.Handle("/api/rekap/", auth.RequireAuth(store)(auth.RequireRole(store, "Admin Prodi", "Kaprodi")(rekapMux)))

	krsHandler := krs.NewHandler(krsService, store)

	daftartungguRepo := daftartunggu.NewRepository(db)
	validator := daftartunggu.NewKRSValidatorAdapter(db, krsService, ksRepo)
	daftartungguService := daftartunggu.NewService(daftartungguRepo, validator)
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			err := daftartungguService.ProsesAntreanBerbatasWaktu(ctx)
			if err != nil {
				log.Printf("Gagal memproses batas waktu daftar tunggu: %v", err)
			}
			cancel()
			<-ticker.C
		}
	}()
	daftartungguHandler := daftartunggu.NewHandler(daftartungguService, store)

	krsMux := http.NewServeMux()
	krsHandler.RegisterRoutes(krsMux)
	rootMux.Handle("/api/krs/", auth.RequireAuth(store)(auth.RequireRole(store, "Mahasiswa")(krsMux)))

	krsAdminMux := http.NewServeMux()
	krs.NewPeriodeHandler(krsService).RegisterRoutes(krsAdminMux)
	daftartungguHandler.RegisterAdminRoutes(krsAdminMux)
	rootMux.Handle("/api/krs/admin/", auth.RequireAuth(store)(auth.RequireRole(store, "Admin Prodi")(krsAdminMux)))

	krsDosenMux := http.NewServeMux()
	krs.NewDosenHandler(krsService, store).RegisterRoutes(krsDosenMux)
	krs.NewDosenKeputusanHandler(krsService, store).RegisterRoutes(krsDosenMux)
	rootMux.Handle("/api/krs/dosen/", auth.RequireAuth(store)(auth.RequireRole(store, "Dosen Wali")(krsDosenMux)))

	krsMahasiswaMux := http.NewServeMux()
	krs.NewMahasiswaHandler(krsService, store).RegisterRoutes(krsMahasiswaMux)
	daftartungguHandler.RegisterRoutes(krsMahasiswaMux)

	// Nilai endpoint untuk mahasiswa (lihat own transkrip dan IPS).
	nilaiRepo = nilai.NewRepository(db)
	nilaiService = nilai.NewService(nilaiRepo)
	krsMahasiswaMux.HandleFunc("GET /api/krs/mahasiswa/nilai/transkrip", func(w http.ResponseWriter, r *http.Request) {
		session, _ := store.Get(r, auth.SessionName)
		nim, _ := session.Values["nim"].(string)
		if nim == "" {
			http.Error(w, "NIM tidak tersedia dalam sesi", http.StatusBadRequest)
			return
		}
		transkrip, err := nilaiService.AmbilTranskripTerbaik(r.Context(), nim)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(transkrip)
	})
	krsMahasiswaMux.HandleFunc("GET /api/krs/mahasiswa/nilai/ips/{semester_id}", func(w http.ResponseWriter, r *http.Request) {
		session, _ := store.Get(r, auth.SessionName)
		nim, _ := session.Values["nim"].(string)
		if nim == "" {
			http.Error(w, "NIM tidak tersedia dalam sesi", http.StatusBadRequest)
			return
		}
		semID, err := strconv.Atoi(r.PathValue("semester_id"))
		if err != nil {
			http.Error(w, "Semester ID tidak valid", http.StatusBadRequest)
			return
		}
		ringkasan, err := nilaiService.HitungIPS(r.Context(), nim, semID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ringkasan)
	})
	krsMahasiswaMux.HandleFunc("GET /api/krs/mahasiswa/nilai/semester/{semester_id}", func(w http.ResponseWriter, r *http.Request) {
		session, _ := store.Get(r, auth.SessionName)
		nim, _ := session.Values["nim"].(string)
		if nim == "" {
			http.Error(w, "NIM tidak tersedia dalam sesi", http.StatusBadRequest)
			return
		}
		semID, err := strconv.Atoi(r.PathValue("semester_id"))
		if err != nil {
			http.Error(w, "Semester ID tidak valid", http.StatusBadRequest)
			return
		}
		riwayat, err := nilaiService.AmbilRiwayatSemester(r.Context(), nim, semID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(riwayat)
	})

	rootMux.Handle("/api/krs/mahasiswa/", auth.RequireAuth(store)(auth.RequireRole(store, "Mahasiswa")(krsMahasiswaMux)))

	rootMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})

	log.Println("=================================")
	log.Println("SISTEM KRS - Server berjalan di http://localhost:8083")
	log.Println("=================================")

	if err := http.ListenAndServe(":8083", rootMux); err != nil {
		log.Fatal(err)
	}
}
