package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
	"modernc.org/sqlite/vfs/xts"
)

//go:embed schema.sql
var schemaSQL string

const SchemaVersion = 15

type Store struct {
	db      *sql.DB
	closer  io.Closer
	jobs    chan func(context.Context) error
	stop    chan struct{}
	done    chan struct{}
	onError func(error)
	once    sync.Once
	mu      sync.Mutex
	closed  bool
	ctx     context.Context
	cancel  context.CancelFunc
}

func Open(path string, onError func(error)) (*Store, error) {
	return open(path, nil, onError)
}

func OpenEncrypted(path string, key []byte, onError func(error)) (*Store, error) {
	if len(key) == 0 {
		return open(path, nil, onError)
	}
	if plainDatabase(path) {
		if err := migrateToEncrypted(path, key); err != nil {
			return nil, fmt.Errorf("encrypt cache: %w", err)
		}
	}
	return open(path, key, onError)
}

func open(path string, key []byte, onError func(error)) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create account directory: %w", err)
	}
	dsn := "file:" + filepath.ToSlash(path)
	var closer io.Closer
	if len(key) == 0 {
		dsn += "?_pragma=busy_timeout(5000)" +
			"&_pragma=journal_mode(WAL)" +
			"&_pragma=synchronous(NORMAL)" +
			"&_pragma=foreign_keys(1)"
	} else {
		name, c, err := xts.Register("", key)
		if err != nil {
			return nil, fmt.Errorf("register encrypted cache: %w", err)
		}
		closer = c
		dsn += "?vfs=" + name +
			"&_pragma=busy_timeout(5000)" +
			"&_pragma=journal_mode(DELETE)" +
			"&_pragma=synchronous(FULL)" +
			"&_pragma=foreign_keys(1)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		if closer != nil {
			_ = closer.Close()
		}
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(0)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		if closer != nil {
			_ = closer.Close()
		}
		return nil, err
	}
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		_ = db.Close()
		if closer != nil {
			_ = closer.Close()
		}
		return nil, fmt.Errorf("create schema: %w", err)
	}
	if err := ensureColumn(ctx, db, "peers", "note", "TEXT NOT NULL DEFAULT ''"); err != nil {
		_ = db.Close()
		if closer != nil {
			_ = closer.Close()
		}
		return nil, err
	}
	if err := ensureColumn(ctx, db, "peers", "blocked", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		_ = db.Close()
		if closer != nil {
			_ = closer.Close()
		}
		return nil, err
	}
	if err := ensureColumn(ctx, db, "dialogs", "notify_sound", "INTEGER NOT NULL DEFAULT 1"); err != nil {
		_ = db.Close()
		if closer != nil {
			_ = closer.Close()
		}
		return nil, err
	}
	if err := ensureColumn(ctx, db, "message_media", "waveform", "BLOB"); err != nil {
		_ = db.Close()
		if closer != nil {
			_ = closer.Close()
		}
		return nil, err
	}
	if err := ensureColumn(ctx, db, "messages", "service_action_json", "TEXT NOT NULL DEFAULT ''"); err != nil {
		_ = db.Close()
		if closer != nil {
			_ = closer.Close()
		}
		return nil, err
	}
	if err := ensureColumn(ctx, db, "messages", "reactions_json", "TEXT NOT NULL DEFAULT '[]'"); err != nil {
		_ = db.Close()
		if closer != nil {
			_ = closer.Close()
		}
		return nil, err
	}
	for _, column := range []struct {
		name string
		sql  string
	}{
		{"url", "TEXT NOT NULL DEFAULT ''"},
		{"webpage_type", "TEXT NOT NULL DEFAULT ''"},
		{"author", "TEXT NOT NULL DEFAULT ''"},
		{"dice_value", "INTEGER NOT NULL DEFAULT 0"},
		{"dice_emoticon", "TEXT NOT NULL DEFAULT ''"},
		{"game_id", "INTEGER NOT NULL DEFAULT 0"},
		{"game_access_hash", "INTEGER NOT NULL DEFAULT 0"},
		{"game_short_name", "TEXT NOT NULL DEFAULT ''"},
		{"invoice_currency", "TEXT NOT NULL DEFAULT ''"},
		{"invoice_total", "INTEGER NOT NULL DEFAULT 0"},
		{"invoice_receipt_id", "INTEGER NOT NULL DEFAULT 0"},
		{"invoice_test", "INTEGER NOT NULL DEFAULT 0"},
		{"invoice_shipping", "INTEGER NOT NULL DEFAULT 0"},
		{"giveaway_quantity", "INTEGER NOT NULL DEFAULT 0"},
		{"giveaway_months", "INTEGER NOT NULL DEFAULT 0"},
		{"giveaway_stars", "INTEGER NOT NULL DEFAULT 0"},
		{"giveaway_until", "INTEGER NOT NULL DEFAULT 0"},
		{"giveaway_winners", "INTEGER NOT NULL DEFAULT 0"},
		{"giveaway_unclaimed", "INTEGER NOT NULL DEFAULT 0"},
		{"giveaway_refunded", "INTEGER NOT NULL DEFAULT 0"},
		{"giveaway_only_new", "INTEGER NOT NULL DEFAULT 0"},
		{"story_peer", "TEXT NOT NULL DEFAULT ''"},
		{"story_id", "INTEGER NOT NULL DEFAULT 0"},
		{"story_mention", "INTEGER NOT NULL DEFAULT 0"},
		{"spoiler", "INTEGER NOT NULL DEFAULT 0"},
		{"paid_stars", "INTEGER NOT NULL DEFAULT 0"},
		{"paid_count", "INTEGER NOT NULL DEFAULT 0"},
		{"paid_unlocked", "INTEGER NOT NULL DEFAULT 0"},
	} {
		if err := ensureColumn(ctx, db, "message_media", column.name, column.sql); err != nil {
			_ = db.Close()
			if closer != nil {
				_ = closer.Close()
			}
			return nil, err
		}
	}
	for _, column := range []struct {
		name string
		sql  string
	}{
		{"translation", "TEXT NOT NULL DEFAULT ''"},
		{"translation_lang", "TEXT NOT NULL DEFAULT ''"},
		{"translation_shown", "INTEGER NOT NULL DEFAULT 0"},
	} {
		if err := ensureColumn(ctx, db, "messages", column.name, column.sql); err != nil {
			_ = db.Close()
			if closer != nil {
				_ = closer.Close()
			}
			return nil, err
		}
	}
	if err := setMeta(ctx, db, "schema_version", fmt.Sprint(SchemaVersion)); err != nil {
		_ = db.Close()
		if closer != nil {
			_ = closer.Close()
		}
		return nil, err
	}
	_ = os.Chmod(path, 0o600)
	if onError == nil {
		onError = func(error) {}
	}
	storeCtx, storeCancel := context.WithCancel(context.Background())
	s := &Store{
		db:      db,
		closer:  closer,
		jobs:    make(chan func(context.Context) error, 1024),
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
		onError: onError,
		ctx:     storeCtx,
		cancel:  storeCancel,
	}
	go s.writeLoop()
	return s, nil
}

func (s *Store) Path() string {
	if s == nil {
		return ""
	}
	var path string
	_ = s.db.QueryRow(`PRAGMA database_list`).Scan(new(int), new(string), &path)
	return path
}

func (s *Store) Compact(ctx context.Context) error {
	if s == nil {
		return nil
	}
	_, err := s.db.ExecContext(ctx, "VACUUM")
	return err
}

func (s *Store) Size() int64 {
	if s == nil {
		return 0
	}
	path := s.Path()
	if path == "" {
		return 0
	}
	var total int64
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if info, err := os.Stat(path + suffix); err == nil {
			total += info.Size()
		}
	}
	return total
}

func plainDatabase(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	header := make([]byte, 16)
	if _, err := io.ReadFull(file, header); err != nil {
		return false
	}
	return string(header) == "SQLite format 3\x00"
}

func migrateToEncrypted(path string, key []byte) error {
	name, closer, err := xts.Register("", key)
	if err != nil {
		return err
	}
	defer closer.Close()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path))
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_, _ = db.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)")
	tmp := path + ".encrypted"
	_ = os.Remove(tmp)
	dest := "file:" + filepath.ToSlash(tmp) + "?vfs=" + name
	query := "VACUUM INTO '" + strings.ReplaceAll(dest, "'", "''") + "'"
	if _, err := db.ExecContext(ctx, query); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := db.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	_ = os.Remove(path + "-wal")
	_ = os.Remove(path + "-shm")
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	_ = os.Chmod(path, 0o600)
	return nil
}

func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) writeLoop() {
	defer close(s.done)
	for {
		select {
		case <-s.stop:
			return
		case job, ok := <-s.jobs:
			if !ok {
				return
			}
			ctx, cancel := context.WithTimeout(s.ctx, 20*time.Second)
			err := job(ctx)
			cancel()
			if err != nil && s.ctx.Err() == nil {
				s.onError(err)
			}
		}
	}
}

func (s *Store) schedule(fn func(context.Context) error) bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	select {
	case s.jobs <- fn:
		return true
	default:
		s.onError(errors.New("store write queue is full"))
		return false
	}
}

func (s *Store) Flush(ctx context.Context) error {
	if s == nil {
		return nil
	}
	done := make(chan struct{})
	ok := s.schedule(func(context.Context) error {
		close(done)
		return nil
	})
	if !ok {
		return errors.New("store is closed")
	}
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Store) Close() error {
	if s == nil {
		return nil
	}
	var err error
	s.once.Do(func() {
		s.mu.Lock()
		s.closed = true
		close(s.jobs)
		s.mu.Unlock()
		select {
		case <-s.done:
		case <-time.After(3 * time.Second):
			close(s.stop)
			s.cancel()
			<-s.done
		}
		err = s.db.Close()
		if s.closer != nil {
			if closeErr := s.closer.Close(); err == nil {
				err = closeErr
			}
		}
	})
	return err
}

func setMeta(ctx context.Context, db *sql.DB, key, value string) error {
	_, err := db.ExecContext(ctx,
		`INSERT INTO meta(key, value) VALUES(?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key, value,
	)
	return err
}

func getMeta(ctx context.Context, db *sql.DB, key string) (string, error) {
	var value string
	err := db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return value, err
}

func ensureColumn(ctx context.Context, db *sql.DB, table, column, declaration string) error {
	rows, err := db.QueryContext(ctx, "PRAGMA table_info("+table+")")
	if err != nil {
		return err
	}
	found := false
	for rows.Next() {
		var (
			cid, notNull, pk int
			name, typ        string
			defaultValue     any
		)
		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultValue, &pk); err != nil {
			rows.Close()
			return err
		}
		if name == column {
			found = true
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if found {
		return nil
	}
	_, err = db.ExecContext(ctx, "ALTER TABLE "+table+" ADD COLUMN "+column+" "+declaration)
	return err
}
