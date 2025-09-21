package kategoric

import (
	"context"
	"embed"
	"encoding/json"
	"goitech/config"
	"goitech/helper"
	kategorim "goitech/model/master/kategori"
	view_b "goitech/vicon/backend"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"github.com/julienschmidt/httprouter"
)

//go:embed view/kategori.gohtml
var ViewKategori embed.FS

func KategoriPage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {

	data := map[string]interface{}{
		"title": "Kategori",
	}
	tmpl := template.New("")
	tmpl = view_b.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewKategori, "view/kategori.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)

}

func ApiKategori(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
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
	data, totalRows, err := kategorim.GetKategori(ctx, config.DB, search, limit, offset)
	if err != nil {
		helper.SendJSONError(w, "Gagal mengambil data", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   true,
		"kategori": data,
		"total":    totalRows,
	})
}

func StoreKategori(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	idStr := r.FormValue("id_kategori")
	id, _ := strconv.Atoi(idStr)
	kategori := r.FormValue("nama")

	req := kategorim.Kategori{Id: id, Nama: kategori}

	var msg string
	var err error

	if req.Id == 0 {
		req, err = kategorim.CreateKategori(ctx, config.DB, req)
		msg = "Kategori berhasil disimpan"

	} else {
		req, err = kategorim.UpdateKategori(ctx, config.DB, req)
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

func DeleteKategori(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	idStr := r.FormValue("id_kategori")
	id, _ := strconv.Atoi(idStr)

	err := kategorim.Delete(ctx, config.DB, id)

	if err != nil {
		http.Error(w, "Gagal menghapus kategori: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  true,
		"message": "Kategori berhasil dihapus",
	})
}
