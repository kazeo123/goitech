package dashboardc

import (
	"embed"
	view_b "goitech/vicon/backend"
	"html/template"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

//go:embed view/dashboard.gohtml
var ViewHomePage embed.FS

func DashboardPage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {

	data := map[string]interface{}{
		"title": "Dashboard",
	}
	tmpl := template.New("")
	tmpl = view_b.Templating(tmpl)
	tmpl = template.Must(tmpl.ParseFS(ViewHomePage, "view/dashboard.gohtml"))
	tmpl.ExecuteTemplate(w, "base", data)

}
