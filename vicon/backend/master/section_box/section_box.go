package section_boxc

import (
	"embed"
	view_b "goitech/vicon/backend"
	"html/template"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

//go:embed view/section_box.gohtml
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
