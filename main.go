package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/vaForge/FileUploader/db"
	"github.com/vaForge/FileUploader/handlers"
	"github.com/vaForge/FileUploader/services"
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

	svc := services.NewFileService(st, "uploads")
	if err := svc.Reconcile(context.Background()); err != nil {
		log.Println("reoncile warning:", err)
	}
	handlers.SetService(svc)

	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/upload", handlers.UploadHandler)
	http.HandleFunc("/download", handlers.DownloadHandler)
	http.HandleFunc("/delete", handlers.DeleteHandler)

	fmt.Println("Server started at http://localhost:8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}
