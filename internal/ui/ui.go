package ui

import (
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Data holds data passed to templates.
type Data struct {
	Judul  string
	User   map[string]any
	Flash  string
	Extra  map[string]any
}

// App holds the parsed templates.
type App struct {
	templates *template.Template
}

// New creates a new UI app by parsing all HTML templates in the given directory.
// Files starting with underscore (_) are treated as partials; other files are pages.
func New(dir string) (*App, error) {
	// Collect all HTML files
	var files []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".html") {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Parse all files into a single template set
	tmpl, err := template.ParseFiles(files...)
	if err != nil {
		return nil, err
	}

	return &App{templates: tmpl}, nil
}

// Render renders a named template with data to the response writer.
func (a *App) Render(w http.ResponseWriter, name string, data Data) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := a.templates.ExecuteTemplate(w, name, data)
	if err != nil {
		http.Error(w, "Gagal render halaman: "+err.Error(), http.StatusInternalServerError)
	}
	return err
}