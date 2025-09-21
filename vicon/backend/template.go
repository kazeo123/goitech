package view_b

import (
	"embed"
	"html/template"
)

//go:embed layout/*.gohtml
var viewFS embed.FS

func Templating(tmpl *template.Template) *template.Template {

	tmpl = template.Must(tmpl.ParseFS(viewFS, "layout/*.gohtml"))
	return tmpl

}
