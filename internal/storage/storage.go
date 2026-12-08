package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const SchemaVersion = 1

var ErrNotInitialized = errors.New("knowledge store is not initialized")
var ErrUnsupportedSchema = errors.New("knowledge store schema version is newer than this Engine")

type Info struct {
	ProjectID       string  `json:"projectId"`
	Path            string  `json:"path"`
	SchemaVersion   int     `json:"schemaVersion"`
	WALMode         bool    `json:"walMode"`
	KnowledgeViewID *string `json:"knowledgeViewId"`
	RecoveryState   string  `json:"recoveryState"`
}

func Path(projectRoot string) (string, error) {
	root, err := filepath.EvalSymlinks(projectRoot)
	if err != nil {
		return "", err
	}
	state := filepath.Join(root, ".state")
	if info, err := os.Lstat(state); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return "", errors.New("project .state must be a real directory")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return filepath.Join(state, "knowledge.db"), nil
}
func uri(path, mode string) string {
	u := url.URL{Scheme: "file", Path: path}
	q := u.Query()
	q.Set("mode", mode)
	q.Set("_busy_timeout", "5000")
	q.Set("_foreign_keys", "on")
	u.RawQuery = q.Encode()
	return u.String()
}
func open(path, mode string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", uri(path, mode))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
func version(ctx context.Context, db *sql.DB) (int, error) {
	var v int
	err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v)
	return v, err
}
func lockProject(projectRoot string) (*os.File, error) {
	path, err := Path(projectRoot)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	lock, err := os.OpenFile(filepath.Join(filepath.Dir(path), "ingest.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		lock.Close()
		return nil, err
	}
	return lock, nil
}
func unlockProject(lock *os.File) { syscall.Flock(int(lock.Fd()), syscall.LOCK_UN); lock.Close() }
func Init(projectID, projectRoot string) (Info, error) {
	lock, err := lockProject(projectRoot)
	if err != nil {
		return Info{}, err
	}
	defer unlockProject(lock)
	return initUnlocked(projectID, projectRoot)
}
func initUnlocked(projectID, projectRoot string) (Info, error) {
	path, err := Path(projectRoot)
	if err != nil {
		return Info{}, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return Info{}, err
	}
	db, err := open(path, "rwc")
	if err != nil {
		return Info{}, err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	v, err := version(ctx, db)
	if err != nil {
		return Info{}, err
	}
	if v > SchemaVersion {
		return Info{}, fmt.Errorf("%w: %d", ErrUnsupportedSchema, v)
	}
	if v == 0 {
		var existing int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'").Scan(&existing); err != nil {
			return Info{}, err
		}
		if existing != 0 {
			return Info{}, fmt.Errorf("%w: unversioned database contains tables", ErrUnsupportedSchema)
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return Info{}, err
		}
		stmts := []string{
			`CREATE TABLE IF NOT EXISTS repository_snapshots (id TEXT PRIMARY KEY, repository_id TEXT NOT NULL, source_revision TEXT NOT NULL, created_at TEXT NOT NULL)`,
			`CREATE TABLE IF NOT EXISTS knowledge_views (id TEXT PRIMARY KEY, created_at TEXT NOT NULL, state TEXT NOT NULL CHECK(state IN ('staging','active','retired')))`,
			`CREATE TABLE IF NOT EXISTS knowledge_view_repositories (view_id TEXT NOT NULL REFERENCES knowledge_views(id), snapshot_id TEXT NOT NULL REFERENCES repository_snapshots(id), PRIMARY KEY(view_id,snapshot_id))`,
			`CREATE TABLE IF NOT EXISTS active_knowledge_view (singleton INTEGER PRIMARY KEY CHECK(singleton=1), view_id TEXT NOT NULL REFERENCES knowledge_views(id))`,
			`PRAGMA user_version=1`,
		}
		for _, stmt := range stmts {
			if _, err := tx.ExecContext(ctx, stmt); err != nil {
				tx.Rollback()
				return Info{}, err
			}
		}
		if err := tx.Commit(); err != nil {
			return Info{}, err
		}
	}
	var journal string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&journal); err != nil {
		return Info{}, err
	}
	return infoFromDB(ctx, db, projectID, path)
}
func ReadInfo(projectID, projectRoot string) (Info, error) {
	path, err := Path(projectRoot)
	if err != nil {
		return Info{}, err
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return Info{}, ErrNotInitialized
	} else if err != nil {
		return Info{}, err
	}
	db, err := open(path, "ro")
	if err != nil {
		return Info{}, err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return infoFromDB(ctx, db, projectID, path)
}
func infoFromDB(ctx context.Context, db *sql.DB, projectID, path string) (Info, error) {
	v, err := version(ctx, db)
	if err != nil {
		return Info{}, err
	}
	if v > SchemaVersion {
		return Info{}, fmt.Errorf("%w: %d", ErrUnsupportedSchema, v)
	}
	if v < SchemaVersion {
		return Info{}, ErrNotInitialized
	}
	var journal string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal); err != nil {
		return Info{}, err
	}
	var view sql.NullString
	err = db.QueryRowContext(ctx, "SELECT view_id FROM active_knowledge_view WHERE singleton=1").Scan(&view)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Info{}, err
	}
	recovery := "clean"
	var staged int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM knowledge_views WHERE state='staging' AND id NOT IN (SELECT view_id FROM active_knowledge_view)").Scan(&staged); err != nil {
		return Info{}, err
	}
	if staged > 0 {
		recovery = "staging"
	}
	var id *string
	if view.Valid {
		v := view.String
		id = &v
	}
	return Info{ProjectID: projectID, Path: path, SchemaVersion: v, WALMode: journal == "wal", KnowledgeViewID: id, RecoveryState: recovery}, nil
}
