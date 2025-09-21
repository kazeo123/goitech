package project

import (
	"context"
	"embed"
	"encoding/json"
	"goitech/config"
	"goitech/helper"
	projectm "goitech/model/project"
	view_b "goitech/vicon/backend"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
)

//go:embed view/project.gohtml
var ViewProject embed.FS

func ProjectPage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {

	data := map[string]interface{}{
		"title": "Project",
	}
	tmpl := template.New("")
	tmpl = view_b.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewProject, "view/project.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)

}

func ApiProject(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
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
		data, totalRows, err := projectm.GetProject(ctx, config.DB, search, slug, limit, offset)
		if err != nil {
			helper.SendJSONError(w, "Gagal mengambil data", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  true,
			"project": data,
			"total":   totalRows,
		})
	} else {
		data, err := projectm.GetProjectDetail(ctx, config.DB, slug)
		if err != nil {
			helper.SendJSONError(w, "Gagal mengambil data", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  true,
			"project": data,
		})
	}
}

func StoreProject(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	idStr := r.FormValue("id_project")
	id, _ := strconv.Atoi(idStr)
	judul := r.FormValue("judul")
	id_kategori := r.FormValue("id_kategori")
	status := r.FormValue("status")
	deskripsi := r.FormValue("deskripsi")
	oldImage := strings.TrimSpace(r.FormValue("oldImage"))
	slug := Slug(judul)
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
		saveDir := "./storage/project/"
		savePath := filepath.Join(saveDir, originName)
		newDBPath := "project/" + originName
		oldBase := filepath.Base(oldImage)

		dst, _ := os.Create(savePath)

		io.Copy(dst, file)
		defer dst.Close()

		gambar = newDBPath

		if oldImage != "" && originName != oldBase {
			_ = os.Remove(filepath.Join(saveDir, oldBase))
		}

	}

	req := projectm.Project{
		Id:       id,
		Judul:    judul,
		Gambar:   gambar,
		Kategori: id_kategori,
		Artikel:  deskripsi,
		Status:   status,
		Slug:     slug}

	var msg string

	if req.Id == 0 {
		req, err = projectm.CreateProject(ctx, config.DB, req)
		msg = "Projek berhasil disimpan"

	} else {
		req, err = projectm.UpdateProject(ctx, config.DB, req)
		msg = "Projek berhasil diupdate"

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

func DeleteProject(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	gambar := r.FormValue("gambar")
	idStr := r.FormValue("id_project")
	id, _ := strconv.Atoi(idStr)

	err := projectm.Delete(ctx, config.DB, id)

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
		"message": "Projek berhasil dihapus",
	})
}

func Slug(s string) string {

	slug := strings.ToLower(s)
	re := regexp.MustCompile(`[^a-z0-9]+`)
	slug = re.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	return slug
}
