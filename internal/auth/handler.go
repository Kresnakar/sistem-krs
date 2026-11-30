package auth

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/sessions"
	"github.com/kresnakar/sistem-krs/internal/ui"
	"golang.org/x/crypto/bcrypt"
)

func LoginHandler(
	db *sql.DB,
	store *sessions.CookieStore,
	app *ui.App,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			data := ui.Data{Judul: "Login"}
			if r.URL.Query().Get("logout") == "1" {
				data.Flash = "Anda telah keluar dari sistem."
			}
			app.Render(w, "pages/login.html", data)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, "Form tidak valid", http.StatusBadRequest)
			return
		}

		username := strings.TrimSpace(r.FormValue("username"))
		password := r.FormValue("password")

		if username == "" || password == "" {
			http.Error(w, "Username dan password wajib diisi", http.StatusBadRequest)
			return
		}

		user, err := GetUserByUsername(db, username)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Username atau password salah", http.StatusUnauthorized)
				return
			}
			http.Error(w, "Terjadi kesalahan server", http.StatusInternalServerError)
			return
		}

		if !user.IsActive {
			http.Error(w, "Akun tidak aktif", http.StatusForbidden)
			return
		}

		if err := bcrypt.CompareHashAndPassword(
			[]byte(user.PasswordHash),
			[]byte(password),
		); err != nil {
			http.Error(w, "Username atau password salah", http.StatusUnauthorized)
			return
		}

		session, err := store.Get(r, SessionName)
		if err != nil {
			// Cookie sesi tidak dapat dibaca (rusak, atau kunci sesi sudah
			// berubah). Buat sesi baru dari nol tanpa membaca cookie lama,
			// sehingga login tetap bisa dilakukan. Cookie baru yang disimpan
			// di bawahnya akan menimpa cookie rusak di browser.
			session = sessions.NewSession(store, SessionName)
			if store.Options != nil {
				session.Options = &sessions.Options{
					Path:     store.Options.Path,
					MaxAge:   store.Options.MaxAge,
					HttpOnly: store.Options.HttpOnly,
					Secure:   store.Options.Secure,
					SameSite: store.Options.SameSite,
				}
			}
		}

		session.Values["user_id"] = user.ID
		session.Values["username"] = user.Username
		session.Values["role"] = user.Role

		if user.NIM.Valid {
			session.Values["nim"] = user.NIM.String
		}

		if user.DosenWaliID.Valid {
			session.Values["dosen_wali_id"] = user.DosenWaliID.Int64
		}

		if err := session.Save(r, w); err != nil {
			http.Error(w, "Gagal menyimpan sesi login", http.StatusInternalServerError)
			return
		}

		var destination string

		switch user.Role {
		case "Mahasiswa":
			destination = "/mahasiswa"
		case "Dosen Wali":
			destination = "/dosen"
		case "Admin Prodi":
			destination = "/admin"
		case "Kaprodi":
			destination = "/kaprodi"
		default:
			http.Error(w, "Role pengguna tidak dikenali", http.StatusForbidden)
			return
		}

		http.Redirect(w, r, destination, http.StatusSeeOther)
	}
}

func LogoutHandler(store *sessions.CookieStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
			return
		}

		session, err := store.Get(r, SessionName)
		if err != nil {
			http.Error(w, "Gagal membaca sesi", http.StatusInternalServerError)
			return
		}

		session.Values = make(map[interface{}]interface{})
		session.Options.MaxAge = -1

		if err := session.Save(r, w); err != nil {
			http.Error(w, "Gagal menghapus sesi", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/?logout=1", http.StatusSeeOther)
	}
}

func GetUserID(session *sessions.Session) (int, bool) {
	value, ok := session.Values["user_id"]
	if !ok {
		return 0, false
	}

	switch id := value.(type) {
	case int:
		return id, true
	case int64:
		return int(id), true
	case string:
		parsed, err := strconv.Atoi(id)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}