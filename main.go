package main

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
)

type PageData struct {
	Files []string
}

var tmpl = template.Must(template.ParseFiles("templates/index.html"))

func main() {

	//Create uploads dir if it doesn't exist
	if err := os.MkdirAll("uploads", 0755); err != nil {
		panic(err)
	}
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/upload", uploadHandler)
	http.HandleFunc("/download", downloadHandler)

	/*
		http.Dir() - use this dir
		http.FileServer(..) - creates a handler capable of serving files
		http.StriPrefix()
		/uploads/cat.png
				│
				v
			Trim prefix
				│
				v
			cat.png
				│
				v
			uploads/cat.png
	*/
	http.Handle(
		"/uploads/",
		http.StripPrefix(
			"/uploads/",
			http.FileServer(http.Dir("uploads")),
		),
	)
	fmt.Println("Server started at http://localhost:8000")
	http.ListenAndServe(":8000", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	entries, err := os.ReadDir("uploads")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	files := make([]string, 0)
	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, entry.Name())
		}
	}

	data := PageData{Files: files}
	tmpl.Execute(w, data)
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	dst, err := os.Create("uploads/" + header.Filename) // Intentional Fault
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)

}

func downloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	filename := r.URL.Query().Get("file")
	if filename == "" {
		http.Error(w, "Missing Filename", http.StatusBadRequest)
		return
	}

	path := "uploads/" + filename
	fmt.Println("Downloading:", filename)
	http.ServeFile(w, r, path)
}
