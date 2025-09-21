package homec

import (
	"context"
	"embed"
	"encoding/json"
	"goitech/config"
	pesanm "goitech/model/pesan"
	projectm "goitech/model/project"
	view_f "goitech/vicon/frontend"
	"html/template"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"
)

//go:embed view/home.gohtml
var ViewHomePage embed.FS

func HomePage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {

	data := map[string]interface{}{
		"title": "Selamat Datang di Goitech.id",
	}
	tmpl := template.New("")
	tmpl = view_f.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewHomePage, "view/home.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)
}

//go:embed view/tentang_kami.gohtml
var ViewTentang embed.FS

func TentangPage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {

	data := map[string]interface{}{
		"title": "Tentang Goitech",
	}
	tmpl := template.New("")
	tmpl = view_f.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewTentang, "view/tentang_kami.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)
}

//go:embed view/detail.gohtml
var ViewProject embed.FS

func DetailProject(w http.ResponseWriter, r *http.Request, c httprouter.Params) {

	data := map[string]interface{}{
		"title": "Detail Proyek",
		"slug":  c.ByName("slug"),
	}
	tmpl := template.New("")
	tmpl = view_f.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewProject, "view/detail.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)
}

//go:embed view/detail_layanan.gohtml
var ViewLayanan embed.FS

func DetailLayanan(w http.ResponseWriter, r *http.Request, c httprouter.Params) {

	data := map[string]interface{}{
		"title": "Detail Layanan",
		"slug":  c.ByName("slug"),
	}
	tmpl := template.New("")
	tmpl = view_f.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewLayanan, "view/detail_layanan.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)
}

//go:embed view/kategori.gohtml
var ViewKategori embed.FS

func KategoriProject(w http.ResponseWriter, r *http.Request, c httprouter.Params) {

	data := map[string]interface{}{
		"title":    "Kategori Proyek",
		"kategori": c.ByName("kategori"),
	}
	tmpl := template.New("")
	tmpl = view_f.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewKategori, "view/kategori.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)
}

func ApiPojectBaru(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	data, err := projectm.GetProjectBaru(ctx, config.DB)

	if err != nil {
		http.Error(w, "Gagal mengambil data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  true,
		"project": data,
	})
}

func StorePesan(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	subject := r.FormValue("subject")
	email := r.FormValue("email")
	pesan := r.FormValue("pesan")
	nama_lengkap := r.FormValue("nama_lengkap")

	req := pesanm.Pesan{
		Nama:    &nama_lengkap,
		Gmail:   &email,
		Subject: &subject,
		Pesan:   &pesan,
	}

	_, err := pesanm.CreatePesan(ctx, config.DB, req)
	if err != nil {
		http.Error(w, "Gagal mengambil data", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": true,
	})

}
