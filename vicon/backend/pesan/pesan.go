package pesanc

import (
	"context"
	"embed"
	"encoding/json"
	"goitech/config"
	"goitech/helper"
	pesanm "goitech/model/pesan"
	view_b "goitech/vicon/backend"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"github.com/julienschmidt/httprouter"
)

//go:embed view/pesan.gohtml
var ViewPesan embed.FS

func PesanPage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {

	data := map[string]interface{}{
		"title": "Kritik dan Saran",
	}
	tmpl := template.New("")
	tmpl = view_b.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewPesan, "view/pesan.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)

}

func ApiPesan(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	search := r.URL.Query().Get("search")
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit
	data, totalRows, err := pesanm.GetPesan(ctx, config.DB, search, limit, offset)
	if err != nil {
		helper.SendJSONError(w, "Gagal mengambil data", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": true,
		"pesan":  data,
		"total":  totalRows,
	})
}

func StorePesan(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	idStr := r.FormValue("id_pesan")
	id, _ := strconv.Atoi(idStr)

	subject := r.FormValue("subject")
	gmail := r.FormValue("email")
	pesan := r.FormValue("pesan")
	nama_lengkap := r.FormValue("nama_lengkap")

	req := pesanm.Pesan{Id: id, Nama: &nama_lengkap, Gmail: &gmail, Subject: &subject, Pesan: &pesan}

	var msg string
	var err error

	if req.Id == 0 {
		req, err = pesanm.CreatePesan(ctx, config.DB, req)
		msg = "Kategori berhasil disimpan"

	} else {
		req, err = pesanm.UpdatePesan(ctx, config.DB, req)
		msg = "Kategori berhasil diupdate"

	}

	if err != nil {
		http.Error(w, "Gagal menyimpan format cetak: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  true,
		"message": msg,
		"data":    req,
	})

}

func DeletePesan(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	idStr := r.FormValue("id_pesan")
	id, _ := strconv.Atoi(idStr)

	err := pesanm.Delete(ctx, config.DB, id)

	if err != nil {
		http.Error(w, "Gagal menghapus pesan: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  true,
		"message": "Pesan berhasil dihapus",
	})
}
