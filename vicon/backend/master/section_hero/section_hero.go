package section_heroc

import (
	"context"
	"embed"
	"encoding/json"
	"goitech/config"
	"goitech/helper"
	section_herom "goitech/model/master/section_hero"
	view_b "goitech/vicon/backend"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"github.com/julienschmidt/httprouter"
)

//go:embed view/section_hero.gohtml
var ViewHomePage embed.FS

func SectionHeroPage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {

	data := map[string]interface{}{
		"title": "Section Hero",
	}
	tmpl := template.New("")
	tmpl = view_b.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewHomePage, "view/section_hero.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)

}

func ApiSectionHero(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	data, err := section_herom.GetSectionHero(ctx, config.DB)
	if err != nil {
		helper.SendJSONError(w, "Gagal mengambil data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":       true,
		"section_hero": data,
	})

}

func SectionHeroPr(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	idStr := r.FormValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}
	judul := r.FormValue("judul")
	subjudul := r.FormValue("sub_judul")
	whatsapp := r.FormValue("whatsapp")
	link := r.FormValue("link")

	req := section_herom.SectionHero{Id: id, Judul: &judul, Subjudul: &subjudul, Whatsapp: &whatsapp, Link: &link}

	_, err = section_herom.UpdateSectionHero(ctx, config.DB, req)

	if err != nil {
		http.Error(w, "Gagal menyimpan Section Hero: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": true,
	})

}
