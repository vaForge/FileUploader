package models

import "time"

type PageData struct {
	Files   []FileMeta
	Message string
	Query   string
}

type FileMeta struct {
	OriginalName string
	StoredName   string
	Size         int64
	ContentType  string
	UploadedAt   time.Time
}
