package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/vaForge/FileUploader/db"
	"github.com/vaForge/FileUploader/handlers"
	"github.com/vaForge/FileUploader/store"
)

func main() {

	//Create uploads dir if it doesn't exist

	if err := os.MkdirAll("uploads", 0755); err != nil {
		panic(err)
	}

	dsn := os.Getenv("DATABASE_URL")

	database, err := db.New(context.Background(), dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	st := store.New(database)

	if err := st.EnsureSchema(context.Background()); err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/upload", handlers.UploadHandler)
	http.HandleFunc("/download", handlers.DownloadHandler)
	http.HandleFunc("/delete", handlers.DeleteHandler)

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
