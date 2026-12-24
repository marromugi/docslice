// Package store keeps the app's own records in SQLite. The contents of a document, and what is said of them, stay in its
// WORK folder; the database points at it.
package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"time"

	"golang.org/x/text/unicode/norm"
	"modernc.org/sqlite"
)

// nfc(name) in a query is name in Unicode's NFC: names are compared by it, as the two ways to write ガ are one name.
func init() {
	sqlite.MustRegisterDeterministicScalarFunction("nfc", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		name, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("nfc takes text, not %T", args[0])
		}
		return norm.NFC.String(name), nil
	})
}

// A Document is one source file the app knows, and the WORK folder its slicing lives in.
type Document struct {
	ID        int64
	Name      string // the source file's name, as shown to the person
	File      string // absolute path of the source file: the app's copy, or the person's own when registered; empty for a row added before uploads
	Work      string // absolute path of the WORK folder
	Folder    string // the folder the person filed it in on the screen; empty for none. Nothing on disk moves with it.
	Kept      bool   // the app keeps its own copy of the file, in one folder with WORK; false when both are the person's own
	Reviewed  bool   // a person marked it reviewed on the screen, and has sent no comments on it since
	Handed    bool   // its slicing is in hand: a slice job of it is queued, starting, or prompted
	CreatedAt time.Time
}

// A NewDocument is a source file to record, its copy and WORK folder already in place.
type NewDocument struct {
	Name      string
	File      string
	Work      string
	Folder    string // the folder to file it in; empty for none
	SHA256    string // hex of the file's SHA-256
	CreatedAt time.Time
}

// A NameTakenError is returned when a move or a folder's rename would put two documents of one name in a folder.
type NameTakenError struct {
	Name   string
	Folder string // empty for the documents in no folder
}

func (e *NameTakenError) Error() string {
	return fmt.Sprintf("folder %q already holds a document named %s", e.Folder, e.Name)
}

// ErrNoDocument is returned for a document the database doesn't hold.
var ErrNoDocument = errors.New("no such document")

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

const documentColumns = "id, name, coalesce(file, ''), work, folder, sha256 IS NOT NULL, reviewed, " +
	"EXISTS (SELECT 1 FROM jobs WHERE jobs.document_id = documents.id AND jobs.kind = '" + string(JobSlice) + "' AND jobs.state IN ('" +
	string(JobQueued) + "', '" + string(JobStarting) + "', '" + string(JobPrompted) + "')), created_at"

// newID is the id a new document takes: past every one there is, and every one there was.
const newID = "(SELECT max(last_id, coalesce((SELECT max(id) FROM documents), 0)) + 1 FROM deleted_documents)"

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

// Add records d and returns it with true. When its folder holds a document of the same name already, it records
// nothing and returns that document, the last added when there are several, with false. One recorded without a file doesn't count: its file is to be added again.
func (s *Store) Add(ctx context.Context, d NewDocument) (Document, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Document{}, false, fmt.Errorf("add document %s: %w", d.Name, err)
	}
	defer tx.Rollback()
	there, err := scanDocument(tx.QueryRowContext(ctx,
		"SELECT "+documentColumns+" FROM documents WHERE folder = ? AND nfc(name) = nfc(?) AND coalesce(file, '') <> '' ORDER BY id DESC LIMIT 1", d.Folder, d.Name))
	if err == nil {
		return there, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Document{}, false, err
	}
	doc, err := scanDocument(tx.QueryRowContext(ctx,
		"INSERT INTO documents (id, name, file, work, folder, sha256, created_at) VALUES ("+newID+", ?, ?, ?, ?, ?, ?) RETURNING "+documentColumns,
		d.Name, d.File, d.Work, d.Folder, d.SHA256, d.CreatedAt.UTC().Format(time.RFC3339Nano)))
	if err != nil {
		return Document{}, false, fmt.Errorf("add document %s: %w", d.Name, err)
	}
	if err := tx.Commit(); err != nil {
		return Document{}, false, fmt.Errorf("add document %s: %w", d.Name, err)
	}
	return doc, true, nil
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
		"INSERT INTO documents (id, name, file, work, created_at) VALUES ("+newID+", ?, ?, ?, ?) ON CONFLICT (work) DO NOTHING",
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

// SetFolder files document id in folder, "" taking it out of any, and returns it; ErrNoDocument when there is none,
// and a *NameTakenError when another document of its name is in that folder.
func (s *Store) SetFolder(ctx context.Context, id int64, folder string) (Document, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Document{}, fmt.Errorf("file document %d: %w", id, err)
	}
	defer tx.Rollback()
	d, err := scanDocument(tx.QueryRowContext(ctx, "SELECT "+documentColumns+" FROM documents WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, ErrNoDocument
	}
	if err != nil {
		return Document{}, err
	}
	if d.Folder == folder {
		return d, nil
	}
	var taken bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM documents WHERE folder = ? AND nfc(name) = nfc(?))", folder, d.Name).Scan(&taken); err != nil {
		return Document{}, fmt.Errorf("look for %s in folder %q: %w", d.Name, folder, err)
	}
	if taken {
		return Document{}, &NameTakenError{Name: d.Name, Folder: folder}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE documents SET folder = ? WHERE id = ?", folder, id); err != nil {
		return Document{}, fmt.Errorf("file document %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return Document{}, fmt.Errorf("file document %d: %w", id, err)
	}
	d.Folder = folder
	return d, nil
}

// SetReviewed marks document id reviewed, or takes the mark off, and returns it; ErrNoDocument when there is none.
func (s *Store) SetReviewed(ctx context.Context, id int64, reviewed bool) (Document, error) {
	d, err := scanDocument(s.db.QueryRowContext(ctx, "UPDATE documents SET reviewed = ? WHERE id = ? RETURNING "+documentColumns, reviewed, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, ErrNoDocument
	}
	if err != nil {
		return Document{}, fmt.Errorf("mark document %d reviewed %t: %w", id, reviewed, err)
	}
	return d, nil
}

// Delete takes document id out of the database; ErrNoDocument when there is none.
// Nothing on disk changes.
func (s *Store) Delete(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("delete document %d: %w", id, err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "DELETE FROM documents WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete document %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete document %d: %w", id, err)
	}
	if n == 0 {
		return ErrNoDocument
	}
	if _, err := tx.ExecContext(ctx, "UPDATE deleted_documents SET last_id = max(last_id, ?)", id); err != nil {
		return fmt.Errorf("delete document %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("delete document %d: %w", id, err)
	}
	return nil
}

// RenameFolder files every document in folder from in folder to instead, and returns how many it moved. Renaming onto
// a folder that holds documents already merges the two, or, when both hold a document of one name, moves nothing and
// gives a *NameTakenError.
func (s *Store) RenameFolder(ctx context.Context, from, to string) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("rename folder %q: %w", from, err)
	}
	defer tx.Rollback()
	if from != to {
		var name string
		err := tx.QueryRowContext(ctx,
			"SELECT name FROM documents WHERE folder = ? AND nfc(name) IN (SELECT nfc(name) FROM documents WHERE folder = ?) ORDER BY name LIMIT 1", from, to).Scan(&name)
		if err == nil {
			return 0, &NameTakenError{Name: name, Folder: to}
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("look for names in both folder %q and %q: %w", from, to, err)
		}
	}
	res, err := tx.ExecContext(ctx, "UPDATE documents SET folder = ? WHERE folder = ?", to, from)
	if err != nil {
		return 0, fmt.Errorf("rename folder %q: %w", from, err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE tidies SET folder = ? WHERE folder = ?", to, from); err != nil {
		return 0, fmt.Errorf("rename folder %q: %w", from, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("rename folder %q: %w", from, err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("rename folder %q: %w", from, err)
	}
	return n, nil
}

func scanDocument(row interface{ Scan(...any) error }) (Document, error) {
	var d Document
	var created string
	if err := row.Scan(&d.ID, &d.Name, &d.File, &d.Work, &d.Folder, &d.Kept, &d.Reviewed, &d.Handed, &created); err != nil {
		return Document{}, fmt.Errorf("read a document row: %w", err)
	}
	var err error
	if d.CreatedAt, err = time.Parse(time.RFC3339Nano, created); err != nil {
		return Document{}, fmt.Errorf("document %d has a malformed created_at %q: %w", d.ID, created, err)
	}
	return d, nil
}
