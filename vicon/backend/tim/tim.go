package tim

import (
	"context"
	"embed"
	"encoding/json"
	"goitech/config"
	"goitech/helper"
	timm "goitech/model/tim"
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

//go:embed view/tim.gohtml
var ViewTim embed.FS

func TimPage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {

	data := map[string]interface{}{
		"title": "Tim",
	}
	tmpl := template.New("")
	tmpl = view_b.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewTim, "view/tim.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)

}

func ApiTim(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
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

	data, totalRows, err := timm.GetTim(ctx, config.DB, search, limit, offset)
	if err != nil {
		helper.SendJSONError(w, "Gagal mengambil data", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": true,
		"tim":    data,
		"total":  totalRows,
	})

}

func StoreTim(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	idStr := r.FormValue("id_team")
	id, _ := strconv.Atoi(idStr)
	nama := r.FormValue("judul")
	jabatan := r.FormValue("jabatan")
	fby := r.FormValue("fby")
	insta := r.FormValue("insta")
	twit := r.FormValue("twit")
	tiktok := r.FormValue("tiktok")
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
		saveDir := "./storage/tim/"
		savePath := filepath.Join(saveDir, originName)
		newDBPath := "tim/" + originName
		oldBase := filepath.Base(oldImage)

		dst, _ := os.Create(savePath)

		io.Copy(dst, file)
		defer dst.Close()

		gambar = newDBPath

		if oldImage != "" && originName != oldBase {
			_ = os.Remove(filepath.Join(saveDir, oldBase))
		}

	}

	req := timm.Tim{
		Id:      id,
		Judul:   nama,
		Gambar:  gambar,
		Jabatan: jabatan,
		Fby:     fby,
		Insta:   insta,
		Tiktok:  tiktok,
		Twit:    twit}

	var msg string

	if req.Id == 0 {
		req, err = timm.CreateTim(ctx, config.DB, req)
		msg = "Tim berhasil disimpan"

	} else {
		req, err = timm.UpdateTim(ctx, config.DB, req)
		msg = "Tim berhasil diupdate"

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

func DeleteTim(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	gambar := r.FormValue("gambar")
	idStr := r.FormValue("id_team")
	id, _ := strconv.Atoi(idStr)

	err := timm.Delete(ctx, config.DB, id)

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
		"message": "Tim berhasil dihapus",
	})
}
