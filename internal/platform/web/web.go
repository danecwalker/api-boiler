package web

import (
	"embed"
	"html/template"
	"net/http"
)

// Templates are embedded and rendered server-side with Go's html/template.
// Add new pages under templates/ and render them through Renderer.
//
//go:embed templates/*.gohtml
var templateFS embed.FS

type Renderer struct {
	templates *template.Template
}

func NewRenderer() (*Renderer, error) {
	tmpl, err := template.ParseFS(templateFS, "templates/*.gohtml")
	if err != nil {
		return nil, err
	}
	return &Renderer{templates: tmpl}, nil
}

func (r *Renderer) Render(w http.ResponseWriter, status int, name string, data any) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	return r.templates.ExecuteTemplate(w, name, data)
}
