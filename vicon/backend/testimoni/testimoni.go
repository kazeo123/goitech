package testimoni

import (
	"context"
	"embed"
	"encoding/json"
	"goitech/config"
	"goitech/helper"
	testimonim "goitech/model/testimoni"
	view_b "goitech/vicon/backend"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
)

//go:embed view/testimoni.gohtml
var ViewTestimoni embed.FS

func TestimoniPage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {

	data := map[string]interface{}{
		"title": "Testimoni",
	}
	tmpl := template.New("")
	tmpl = view_b.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewTestimoni, "view/testimoni.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)

}

func ApiTestimoni(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	search := r.URL.Query().Get("search")
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	slug := r.URL.Query().Get("slug")
	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit
	if slug == "" {
		data, totalRows, err := testimonim.GetTestimoni(ctx, config.DB, search, slug, limit, offset)
		if err != nil {
			helper.SendJSONError(w, "Gagal mengambil data", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    true,
			"testimoni": data,
			"total":     totalRows,
		})
	} else {
		data, err := testimonim.GetTestimoniDetail(ctx, config.DB, slug)
		if err != nil {
			helper.SendJSONError(w, "Gagal mengambil data", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    true,
			"testimoni": data,
		})
	}
}

func StoreTestimoni(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	idStr := r.FormValue("id_mitra")
	id, _ := strconv.Atoi(idStr)
	judul := r.FormValue("judul")
	deskripsi := r.FormValue("deskripsi")
	link := r.FormValue("link")
	alamat := r.FormValue("alamat")
	no_hp := r.FormValue("no_hp")
	oldImage := strings.TrimSpace(r.FormValue("oldImage"))

	gambar := oldImage

	file, header, err := r.FormFile("gambar")
	if err != nil {
		log.Println(err)
		file = nil
		header = nil
		gambar = ""
	} else {
		defer file.Close()

		base := filepath.Base(header.Filename)

		originName := strings.ReplaceAll(base, " ", "_")
		saveDir := "./storage/testimoni/"
		savePath := filepath.Join(saveDir, originName)
		newDBPath := "testimoni/" + originName
		oldBase := filepath.Base(oldImage)

		dst, _ := os.Create(savePath)

		io.Copy(dst, file)
		defer dst.Close()

		gambar = newDBPath

		if oldImage != "" && originName != oldBase {
			_ = os.Remove(filepath.Join(saveDir, oldBase))
		}

	}

	req := testimonim.Testimoni{
		Id:      id,
		Judul:   judul,
		Gambar:  &gambar,
		Artikel: &deskripsi,
		Alamat:  alamat,
		Link:    &link,
		No_hp:   no_hp,
	}

	var msg string

	if req.Id == 0 {
		req, err = testimonim.CreateTestimoni(ctx, config.DB, req)
		msg = "Testimoni berhasil disimpan"

	} else {
		req, err = testimonim.UpdateTestimoni(ctx, config.DB, req)
		msg = "Testimoni berhasil diupdate"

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

func DeleteTestimoni(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	gambar := r.FormValue("gambar")
	idStr := r.FormValue("id_mitra")
	id, _ := strconv.Atoi(idStr)

	err := testimonim.Delete(ctx, config.DB, id)

	if gambar != "" {
		err = os.Remove("./storage/" + gambar)
		if err != nil && !os.IsNotExist(err) {
			log.Println("Gagal menghapus file:", err)
		}
	}

	if err != nil {
		http.Error(w, "Gagal menghapus kategori: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  true,
		"message": "Testimoni berhasil dihapus",
	})
}
