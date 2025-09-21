package profil

import (
	"context"
	"embed"
	"encoding/json"
	"goitech/config"
	"goitech/helper"
	profilm "goitech/model/profil"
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

//go:embed view/profil.gohtml
var ViewProfil embed.FS

func ProfilPage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {

	data := map[string]interface{}{
		"title": "Profil",
	}
	tmpl := template.New("")
	tmpl = view_b.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewProfil, "view/profil.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)

}

func ApiProfil(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	data, err := profilm.GetProfil(ctx, config.DB)
	if err != nil {
		helper.SendJSONError(w, "Gagal mengambil data", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": true,
		"profil": data,
	})

}

func StoreProfil(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	idStr := r.FormValue("id_profil")
	id, _ := strconv.Atoi(idStr)
	title := r.FormValue("title")
	hp := r.FormValue("hp")
	gmail := r.FormValue("gmail")
	alamat := r.FormValue("alamat")
	link := r.FormValue("link")
	yt := r.FormValue("yt")
	insta := r.FormValue("insta")
	fby := r.FormValue("fby")
	tiktok := r.FormValue("tiktok")
	deskripsi := r.FormValue("deskripsi")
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
		saveDir := "./storage/profil/"
		savePath := filepath.Join(saveDir, originName)
		newDBPath := "profil/" + originName
		oldBase := filepath.Base(oldImage)

		dst, _ := os.Create(savePath)

		io.Copy(dst, file)
		defer dst.Close()

		gambar = newDBPath

		if oldImage != "" && originName != oldBase {
			_ = os.Remove(filepath.Join(saveDir, oldBase))
		}

	}

	req := profilm.Profil{
		ID:      id,
		Title:   title,
		Logo:    gambar,
		Alamat:  alamat,
		Fby:     fby,
		Insta:   insta,
		Yt:      yt,
		Tentang: deskripsi,
		Tiktok:  tiktok,
		Gmail:   gmail,
		Link:    link,
		Hp:      hp}

	var msg string

	res, err := profilm.UpdateProfilM(ctx, config.DB, &req)
	msg = "Tim berhasil diupdate"

	if err != nil {
		http.Error(w, "Gagal menyimpan profil: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  true,
		"message": msg,
		"data":    res,
	})

}
