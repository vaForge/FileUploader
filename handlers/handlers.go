package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/vaForge/FileUploader/models"
)

const maxUploadSize = 20 << 20 // 20 MB

var allowedContentTypes = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/gif":       true,
	"application/pdf": true,
	"text/plain":      true,
}

var (
	tmpl     = template.Must(template.ParseFiles("templates/index.html"))
	metaFile = "uploads/meta.json"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// entries, err := os.ReadDir("uploads") //removed this part
	// if err != nil {
	// 	http.Error(w, err.Error(), http.StatusInternalServerError)
	// 	return
	// }

	// files := make([]string, 0)
	// for _, entry := range entries {
	// 	if !entry.IsDir() {
	// 		files = append(files, entry.Name())
	// 	}
	// }
	files, err := loadMetaData()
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

	//Detect actual content-type from bytes not from extension
	detectedType, err := detectContentType(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if !allowedContentTypes[detectedType] {
		http.Error(w, "unsupported file type: "+detectedType, http.StatusUnsupportedMediaType)
		return
	}

	//Keep only the final filenamepart and remove obv bad input
	safeName := sanitizeFilename(header.Filename)

	if safeName == "" {
		http.Error(w, "invalid filename", http.StatusBadRequest)
		return
	}

	//Make the stored file name unique
	finalName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), safeName)
	dstPath := filepath.Join("uploads", finalName)

	dst, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	defer dst.Close()

	size, err := io.Copy(dst, file) //include size param
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	files, err := loadMetaData()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	files = append(files, models.FileMeta{
		OriginalName: header.Filename,
		StoredName:   finalName,
		Size:         size,
		ContentType:  detectedType,
		UploadedAt:   time.Now(),
	})

	if err := SaveMetadata(files); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	msg := url.QueryEscape(fmt.Sprintf("uploaded %s (%s)", finalName, detectedType))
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
	filename = sanitizeFilename(filename)
	if filename == "" {
		http.Error(w, "Invalid FileName", http.StatusBadRequest)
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

	filename = sanitizeFilename(filename)
	if filename == "" {
		http.Error(w, "invalid filename", http.StatusBadRequest)
		return
	}

	path := filepath.Join("uploads", filename)

	if err := os.Remove(path); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	files, err := loadMetaData()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	filtered := files[:0]
	for _, f := range files {
		if f.StoredName != filename {
			filtered = append(filtered, f)
		}
	}

	if err := SaveMetadata(filtered); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
func sanitizeFilename(name string) string {
	name = filepath.Base(name)
	name = strings.TrimSpace(name)
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "\\", "_")
	return name
}

func detectContentType(file io.ReadSeeker) (string, error) {
	buf := make([]byte, 512)

	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return "", err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	return http.DetectContentType(buf[:n]), nil
}

func loadMetaData() ([]models.FileMeta, error) {

	b, err := os.ReadFile(metaFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.FileMeta{}, nil
		}
		return nil, err
	}

	var files []models.FileMeta
	if err := json.Unmarshal(b, &files); err != nil {
		return nil, err
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].UploadedAt.After(files[j].UploadedAt)
	})

	return files, nil
}

func SaveMetadata(files []models.FileMeta) error {
	b, err := json.MarshalIndent(files, " ", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(metaFile, b, 0644)
}
