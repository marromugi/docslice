// Package store keeps the app's own records in SQLite. The contents of a document stay in its WORK folder; the
// database points at it, and holds the replies people write until they are sent into it.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// A Document is one source file the app knows, and the WORK folder its slicing lives in.
type Document struct {
	ID        int64
	Name      string // the source file's name, as shown to the person
	File      string // absolute path of the source file: the app's copy, or the person's own when registered; empty for a row added before uploads
	Work      string // absolute path of the WORK folder
	Folder    string // the folder the person filed it in on the screen; empty for none. Nothing on disk moves with it.
	CreatedAt time.Time
}

// A NewDocument is a source file to record, its copy and WORK folder already in place.
type NewDocument struct {
	Name      string
	File      string
	Work      string
	SHA256    string // hex of the file's SHA-256; one document per content
	CreatedAt time.Time
}

// Store is the app's database.
type Store struct {
	db *sql.DB
}

// Open opens the database at path, creating it when missing, and migrates its schema to the newest version.
func Open(ctx context.Context, path string) (*Store, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve the database path %s: %w", path, err)
	}
	q := url.Values{}
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "busy_timeout(5000)")
	q.Set("_txlock", "immediate")
	dsn := (&url.URL{Scheme: "file", Path: filepath.ToSlash(abs), RawQuery: q.Encode()}).String()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open the database %s: %w", abs, err)
	}
	if err := migrate(ctx, db, migrations()); err != nil {
		db.Close()
		return nil, fmt.Errorf("prepare the database %s: %w", abs, err)
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

const documentColumns = "id, name, coalesce(file, ''), work, folder, created_at"

// Documents lists every document, the most recently added first.
func (s *Store) Documents(ctx context.Context) ([]Document, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+documentColumns+" FROM documents ORDER BY id DESC")
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	defer rows.Close()
	docs := []Document{}
	for rows.Next() {
		d, err := scanDocument(rows)
		if err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	return docs, nil
}

// Document returns document id, or ErrNoDocument.
func (s *Store) Document(ctx context.Context, id int64) (Document, error) {
	d, err := scanDocument(s.db.QueryRowContext(ctx, "SELECT "+documentColumns+" FROM documents WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, ErrNoDocument
	}
	return d, err
}

// Add records d and returns it with true. When a document with the same SHA256 is recorded already, it records
// nothing and returns that document with false.
func (s *Store) Add(ctx context.Context, d NewDocument) (Document, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Document{}, false, fmt.Errorf("add document %s: %w", d.Name, err)
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx,
		"INSERT INTO documents (name, file, work, sha256, created_at) VALUES (?, ?, ?, ?, ?) ON CONFLICT (sha256) DO NOTHING RETURNING id",
		d.Name, d.File, d.Work, d.SHA256, d.CreatedAt.UTC().Format(time.RFC3339Nano)).Scan(&id)
	created := !errors.Is(err, sql.ErrNoRows)
	if err != nil && created {
		return Document{}, false, fmt.Errorf("add document %s: %w", d.Name, err)
	}
	doc, err := scanDocument(tx.QueryRowContext(ctx, "SELECT "+documentColumns+" FROM documents WHERE sha256 = ?", d.SHA256))
	if err != nil {
		return Document{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return Document{}, false, fmt.Errorf("add document %s: %w", d.Name, err)
	}
	return doc, created, nil
}

// Register records the source file at file, an absolute path, and the WORK folder it is sliced in, both left where they
// are, and returns the document with true. A WORK already recorded gives its document and false: one registered before
// takes the file and name given now, and one the app keeps its own copy for is left as it is.
func (s *Store) Register(ctx context.Context, file, work string, at time.Time) (Document, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Document{}, false, fmt.Errorf("register %s: %w", file, err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx,
		"INSERT INTO documents (name, file, work, created_at) VALUES (?, ?, ?, ?) ON CONFLICT (work) DO NOTHING",
		filepath.Base(file), file, work, at.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return Document{}, false, fmt.Errorf("register %s: %w", file, err)
	}
	added, err := res.RowsAffected()
	if err != nil {
		return Document{}, false, fmt.Errorf("register %s: %w", file, err)
	}
	if added == 0 {
		if _, err := tx.ExecContext(ctx, "UPDATE documents SET name = ?, file = ? WHERE work = ? AND sha256 IS NULL",
			filepath.Base(file), file, work); err != nil {
			return Document{}, false, fmt.Errorf("register %s: %w", file, err)
		}
	}
	doc, err := scanDocument(tx.QueryRowContext(ctx, "SELECT "+documentColumns+" FROM documents WHERE work = ?", work))
	if err != nil {
		return Document{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return Document{}, false, fmt.Errorf("register %s: %w", file, err)
	}
	return doc, added > 0, nil
}

// SetFolder files document id in folder, "" taking it out of any, and returns it; ErrNoDocument when there is none.
func (s *Store) SetFolder(ctx context.Context, id int64, folder string) (Document, error) {
	d, err := scanDocument(s.db.QueryRowContext(ctx,
		"UPDATE documents SET folder = ? WHERE id = ? RETURNING "+documentColumns, folder, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, ErrNoDocument
	}
	return d, err
}

// RenameFolder files every document in folder from in folder to instead, and returns how many it moved. Renaming onto
// a folder that holds documents already merges the two.
func (s *Store) RenameFolder(ctx context.Context, from, to string) (int64, error) {
	res, err := s.db.ExecContext(ctx, "UPDATE documents SET folder = ? WHERE folder = ?", to, from)
	if err != nil {
		return 0, fmt.Errorf("rename folder %q: %w", from, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("rename folder %q: %w", from, err)
	}
	return n, nil
}

func scanDocument(row interface{ Scan(...any) error }) (Document, error) {
	var d Document
	var created string
	if err := row.Scan(&d.ID, &d.Name, &d.File, &d.Work, &d.Folder, &created); err != nil {
		return Document{}, fmt.Errorf("read a document row: %w", err)
	}
	var err error
	if d.CreatedAt, err = time.Parse(time.RFC3339Nano, created); err != nil {
		return Document{}, fmt.Errorf("document %d has a malformed created_at %q: %w", d.ID, created, err)
	}
	return d, nil
}
