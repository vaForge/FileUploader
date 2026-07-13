package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/vaForge/FileUploader/models"
	"github.com/vaForge/FileUploader/services"
)

var tmpl = template.Must(template.ParseFiles("templates/index.html"))
var appService *services.FileService

const maxUploadSize = 20 << 20 // 20 MB

func SetService(s *services.FileService) {
	appService = s
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	files, err := appService.ListFiles(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))

	filtered := make([]models.FileMeta, 0)
	for _, f := range files {
		if query == "" || strings.Contains(strings.ToLower(f.OriginalName), query) || strings.Contains(strings.ToLower(f.StoredName), query) {
			filtered = append(filtered, f)
		}
	}
	data := models.PageData{
		Files:   filtered,
		Message: r.URL.Query().Get("msg"),
		Query:   r.URL.Query().Get("q"),
	}
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	//Hard Limit on total request body size
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file too large or missing", http.StatusRequestEntityTooLarge)
		return
	}
	defer file.Close()

	meta, err := appService.Upload(r.Context(), file, header.Filename)
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "invalid filename"):
			http.Error(w, msg, http.StatusBadRequest)
		case strings.Contains(msg, "unsupported file type"):
			http.Error(w, msg, http.StatusUnsupportedMediaType)
		default:
			http.Error(w, msg, http.StatusInternalServerError)
		}
		return
	}

	msg := url.QueryEscape(fmt.Sprintf("uploaded %s (%s)", meta.OriginalName, meta.ContentType))
	http.Redirect(w, r, "/?msg="+msg, http.StatusSeeOther)
}

func DownloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	filename := r.URL.Query().Get("file")
	if filename == "" {
		http.Error(w, "Missing Filename", http.StatusBadRequest)
		return
	}

	filename = filepath.Base(strings.TrimSpace(filename))
	if filename == "" || filename == "." {
		http.Error(w, "Invalid Filename", http.StatusBadRequest)
		return
	}

	path := filepath.Join("uploads", filename)
	http.ServeFile(w, r, path)
}

func DeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	filename := r.URL.Query().Get("file")
	if filename == "" {
		http.Error(w, "Missing filename", http.StatusBadRequest)
		return
	}

	if err := appService.Delete(r.Context(), filename); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
