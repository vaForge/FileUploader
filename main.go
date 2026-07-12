package main

import (
	"fmt"
	"html/template"
	"net/http"
)

var page = template.Must(template.New("index").Parse(`
<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<title>File Uploader</title>
</head>
<body>
	<h1>File Uploader</h1>
	<form action="/upload" method="post" enctype="multipart/form-data">
		<input type="file" name="file" required>
		<input type="submit" value="Upload">
	</form>
</body>
</html>
`))

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/upload", uploadHandler)

	fmt.Println("Server started at http://localhost:8000")
	http.ListenAndServe(":8000", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_ = page.Execute(w, nil)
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

	fmt.Fprintf(w, "Uploaded: %s\n", header.Filename)
	fmt.Fprintf(w, "Size: %d bytes\n", header.Size)

}
