package store

import (
	"context"
	"fmt"

	"github.com/vaForge/FileUploader/db"
	"github.com/vaForge/FileUploader/models"
)

/*
Why add store abstraction?
A) Separation of Concerns ;
  - Isolatoin of Infra vs Business logic : db pkg handles the how (
    managing the connection pools,lifetimes,idle timeouts, & conn to PostgresSql)
    .The store pkg handles the what (executing fileuploader queries,tables,mapping results to domain models)
  - Fat DB anti-pattern : app grows to have tables for Users, Files, Payments, and Logs, attaching 50+ different query methods to a single db.
    DB struct makes it bloated and hard to maintain. By creating a store, you keep the database configuration pristine.
  - Easier Testing & Mocking without spinning a real phy db , can turn the Store intoa Go interface
*/

type FileStore interface {
	ListFiles(ctx context.Context) ([]models.FileMeta, error)
	AppendFile(ctx context.Context, f models.FileMeta) error
	DeleteFileByStoredName(ctx context.Context, storedName string) error
}

type Store struct {
	DB *db.DB //holds ptr to initalised db.DB
}

// factory function that initalises n returns store instance
func New(d *db.DB) *Store {
	return &Store{DB: d}
}

func (s *Store) EnsureSchema(ctx context.Context) error {
	const query = `
		CREATE TABLE IF NOT EXISTS files (
		id BIGSERIAL PRIMARY KEY,
		original_name TEXT NOT NULL,
		stored_name TEXT NOT NULL UNIQUE,
		size_bytes BIGINT NOT NULL,
		content_type TEXT NOT NULL,
		uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`

	_, err := s.DB.Pool.Exec(ctx, query)
	return err
}

func (s *Store) ListFiles(ctx context.Context) ([]models.FileMeta, error) {
	const query = `
		SELECT id, original_name, stored_name, size_bytes, content_type, uploaded_at
		FROM files
		ORDER BY uploaded_at DESC;
	`

	rows, err := s.DB.Pool.Query(ctx, query) //executes query and retursn pgx.Rows iterator
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := make([]models.FileMeta, 0)
	for rows.Next() {
		var f models.FileMeta
		if err := rows.Scan(
			&f.ID,
			&f.OriginalName,
			&f.StoredName,
			&f.Size,
			&f.ContentType,
			&f.UploadedAt,
		); err != nil {
			return nil, err
		}
		files = append(files, f)
	}

	return files, rows.Err()
}

func (s *Store) AppendFile(ctx context.Context, f models.FileMeta) error {
	const query = `
		INSERT INTO files (original_name, stored_name, size_bytes, content_type, uploaded_at)
		VALUES ($1, $2, $3, $4, $5);
	`

	_, err := s.DB.Pool.Exec(
		ctx,
		query,
		f.OriginalName,
		f.StoredName,
		f.Size,
		f.ContentType,
		f.UploadedAt,
	)
	return err
}

func (s *Store) DeleteFileByStoredName(ctx context.Context, storedName string) error {
	const query = `DELETE FROM files WHERE stored_name = $1;`

	ct, err := s.DB.Pool.Exec(ctx, query, storedName) //ct captures pgconn.CommandTag obj return by Exec contains info abt exectured SQL comd
	if err != nil {
		return err
	}

	if ct.RowsAffected() == 0 {
		return fmt.Errorf("file not found")
	}

	return nil
}
