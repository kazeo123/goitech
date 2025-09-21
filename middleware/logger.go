package middleware

import (
	"database/sql"
	"goitech/config"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"
)

const IdleTimeout = 15 * time.Minute

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !config.SessionManager.GetBool(ctx, "authenticated") {
			if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		config.SessionManager.Put(ctx, "last_activity", time.Now().Unix())

		next.ServeHTTP(w, r)
	})
}

func Adapt(h httprouter.Handle, mw func(http.Handler) http.Handler) httprouter.Handle {

	return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
		handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h(w, r, ps)
		}))
		handler.ServeHTTP(w, r)
	}
}

func ApiMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			http.Error(w, "Unauthorized: token kosong", http.StatusUnauthorized)
			clearSession(w, r)
			return
		}

		// Validasi token di DB
		var id int
		err := config.DB.QueryRow("SELECT id_user FROM user WHERE token = ?", token).Scan(&id)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "Unauthorized: token tidak valid", http.StatusUnauthorized)
			} else {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		// Token valid
		next.ServeHTTP(w, r)
	})
}

func clearSession(w http.ResponseWriter, r *http.Request) {
	_ = config.SessionManager.Destroy(r.Context())
}
