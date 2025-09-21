package authc

import (
	"embed"
	"encoding/json"
	"goitech/config"
	loginm "goitech/model/login"
	view_b "goitech/vicon/backend"
	"html/template"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

//go:embed view/login.gohtml
var ViewHomePage embed.FS

func LoginPage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {

	data := map[string]interface{}{
		"title": "Login Goitech.id",
	}
	tmpl := template.New("")
	tmpl = view_b.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewHomePage, "view/login.gohtml"))
	tmpl.ExecuteTemplate(w, "login", data)

}

func LoginProcess(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	user, ok := loginm.Authenticate(username, password)
	if ok {
		config.SessionManager.Put(r.Context(), "authenticated", true)
		config.SessionManager.Put(r.Context(), "username", user.Username)
		config.SessionManager.Put(r.Context(), "nama_user", user.Nama)
		config.SessionManager.Put(r.Context(), "id_user", user.ID)
		config.SessionManager.Put(r.Context(), "level", user.Level)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  true,
			"token":   user.Token,
			"level":   user.Level,
			"message": "Login berhasil",
		})
		return
	}

	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}

func Logout(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {

	if err := config.SessionManager.Destroy(r.Context()); err != nil {
		http.Error(w, "Gagal menghapus sesi", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  true,
		"message": "Logout berhasil",
	})
}
