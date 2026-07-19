package services

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/vaForge/FileUploader/models"
	"github.com/vaForge/FileUploader/store"
)

type FileService struct {
	store              store.FileStore
	uploadDir          string
	maxUploadSize      int64
	allowedContentType map[string]bool
}

func NewFileService(st store.FileStore, uploadDir string) *FileService {
	return &FileService{
		store:     st,
		uploadDir: uploadDir,
		allowedContentType: map[string]bool{
			"image/jpeg":                true,
			"image/png":                 true,
			"image/gif":                 true,
			"application/pdf":           true,
			"text/plain":                true,
			"text/plain; charset=utf-8": true,
		},
	}
}

func (s *FileService) ListFiles(ctx context.Context) ([]models.FileMeta, error) {
	return s.store.ListFiles(ctx)
}

func (s *FileService) Upload(ctx context.Context, src multipart.File, originalName string) (models.FileMeta, error) {
	safeName := sanitizeFilename(originalName)
	if safeName == "" {
		return models.FileMeta{}, fmt.Errorf("invalid filename")
	}

	contentType, err := detectContentType(src)
	if err != nil {
		return models.FileMeta{}, err
	}

	if !s.allowedContentType[contentType] {
		return models.FileMeta{}, fmt.Errorf("unsupported file type: %s", contentType)
	}

	storedName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), safeName)
	dstPath := filepath.Join(s.uploadDir, storedName)

	dst, err := os.Create(dstPath)
	if err != nil {
		return models.FileMeta{}, err
	}
	defer dst.Close()

	size, err := io.Copy(dst, src)
	if err != nil {
		_ = os.Remove(dstPath)
		return models.FileMeta{}, err
	}

	meta := models.FileMeta{
		OriginalName: originalName,
		StoredName:   storedName,
		Size:         size,
		ContentType:  contentType,
		UploadedAt:   time.Now(),
	}

	if err := s.store.AppendFile(ctx, meta); err != nil {
		_ = os.Remove(dstPath)
		return models.FileMeta{}, err
	}

	return meta, nil
}

func (s *FileService) Delete(ctx context.Context, storedName string) error {
	storedName = sanitizeFilename(storedName)
	if storedName == "" {
		return fmt.Errorf("invalid filename")
	}

	path := filepath.Join(s.uploadDir, storedName)

	// If the file is already missing, still try to remove its metadata.
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}

	return s.store.DeleteFileByStoredName(ctx, storedName)
}

func (s *FileService) Reconcile(ctx context.Context) error {
	entries, err := os.ReadDir(s.uploadDir)
	if err != nil {
		return err
	}

	dbFiles, err := s.store.ListFiles(ctx)
	if err != nil {
		return err
	}
	dbByStored := make(map[string]models.FileMeta, len(dbFiles))
	for _, f := range dbFiles {
		dbByStored[f.StoredName] = f

	}

	diskSet := make(map[string]struct{})
	var firstErr error

	//1) Add missing DB rows for files that exist on disk
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		diskSet[name] = struct{}{}

		if _, ok := dbByStored[name]; ok {
			continue
		}

		fullPath := filepath.Join(s.uploadDir, name)

		stat, err := os.Stat(fullPath)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}

		f, err := os.Open(fullPath)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}

		contentType, err := detectContentType(f)
		_ = f.Close()
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}

		meta := models.FileMeta{
			OriginalName: restoreOriginalName(name),
			StoredName:   name,
			Size:         stat.Size(),
			ContentType:  contentType,
			UploadedAt:   stat.ModTime(),
		}

		if err := s.store.AppendFile(ctx, meta); err != nil {
			if firstErr == nil {
				firstErr = err
			}
		}
	}

	//2) Remove DB rows for files missing from disk
	for _, f := range dbFiles {
		if _, ok := diskSet[f.StoredName]; ok {
			continue
		}

		if err := s.store.DeleteFileByStoredName(ctx, f.StoredName); err != nil {
			if firstErr == nil {
				firstErr = err
			}
		}
	}

	return firstErr
}

func restoreOriginalName(storedName string) string {
	parts := strings.SplitN(storedName, "_", 2)
	if len(parts) == 2 {
		//best-effort recovery of stored safe filename
		return parts[1]
	}
	return storedName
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
