package snippets

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	_ "modernc.org/sqlite" // Pure-Go SQLite driver (no CGO) with built-in FTS5 support.
)

// CodeNote represents a reusable code snippet/note indexed in SQLite FTS5.
type CodeNote struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Language    string   `json:"language"`
	Code        string   `json:"code"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Pinned      bool     `json:"pinned"`
	CreatedAt   int64    `json:"createdAt"`
	UpdatedAt   int64    `json:"updatedAt"`
}

// TagCount reports how many code notes carry a given tag.
type TagCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// NoteStore manages CodeNotes in a pure-Go SQLite database with FTS5 full-text search.
type NoteStore struct {
	db *sql.DB
}

// NewNoteStore opens (or initializes) a SQLite FTS5 database at dbPath.
// Pass ":memory:" in unit tests for an isolated in-memory database.
func NewNoteStore(dbPath string) (*NoteStore, error) {
	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file:") {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("create notes db dir: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite db: %w", err)
	}
	// SQLite handles concurrent readers best with a single writer connection in WAL mode.
	db.SetMaxOpenConns(1)

	store := &NoteStore{db: db}
	if err := store.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

// Close closes the underlying SQLite database handle.
func (s *NoteStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *NoteStore) migrate() error {
	stmts := []string{
		`PRAGMA journal_mode = WAL;`,
		`PRAGMA busy_timeout = 5000;`,
		`CREATE TABLE IF NOT EXISTS meta (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS code_notes (
			id          TEXT PRIMARY KEY,
			title       TEXT NOT NULL,
			language    TEXT NOT NULL DEFAULT '',
			code        TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			tags_csv    TEXT NOT NULL DEFAULT '',
			pinned      INTEGER NOT NULL DEFAULT 0,
			created_at  INTEGER NOT NULL,
			updated_at  INTEGER NOT NULL
		);`,
		`CREATE VIRTUAL TABLE IF NOT EXISTS code_notes_fts USING fts5(
			id UNINDEXED,
			title,
			language,
			code,
			description,
			tags_csv,
			tokenize = 'unicode61 remove_diacritics 2'
		);`,
	}

	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("sqlite migrate (%s): %w", stmt[:min(40, len(stmt))], err)
		}
	}

	return s.seedOnce(context.Background())
}

func (s *NoteStore) seedOnce(ctx context.Context) error {
	var val string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = 'seeded_v1'`).Scan(&val)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	starters := []CodeNote{
		{
			Title:       "Go Context-Bounded exec.Command",
			Language:    "go",
			Description: "Run external CLI tools safely with timeout and argument slice (no shell interpolation).",
			Tags:        []string{"go", "security", "cli"},
			Pinned:      true,
			Code: "ctx, cancel := context.WithTimeout(parentCtx, 15*time.Second)\n" +
				"defer cancel()\n" +
				"cmd := exec.CommandContext(ctx, \"git\", \"status\", \"--porcelain=v2\")\n" +
				"out, err := cmd.CombinedOutput()",
		},
		{
			Title:       "SQLite FTS5 Ranked Prefix Query",
			Language:    "sql",
			Description: "Full-text search with BM25 column weights in pure-Go SQLite.",
			Tags:        []string{"sql", "sqlite", "fts5"},
			Pinned:      false,
			Code: "SELECT n.id, n.title, bm25(code_notes_fts, 0.0, 10.0, 4.0, 5.0, 3.0, 8.0) AS rank\n" +
				"FROM code_notes_fts\n" +
				"JOIN code_notes n ON n.id = code_notes_fts.id\n" +
				"WHERE code_notes_fts MATCH '\"http\"*'\n" +
				"ORDER BY n.pinned DESC, rank ASC;",
		},
	}

	for _, n := range starters {
		if _, err := s.Upsert(ctx, n); err != nil {
			return err
		}
	}
	_, err = s.db.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key, value) VALUES ('seeded_v1', '1')`)
	return err
}

// Upsert inserts a new code note or updates an existing one, keeping the FTS5 index in sync.
func (s *NoteStore) Upsert(ctx context.Context, note CodeNote) (CodeNote, error) {
	note.Title = strings.TrimSpace(note.Title)
	if note.Title == "" {
		return CodeNote{}, errors.New("code note title is required")
	}
	note.Language = strings.ToLower(strings.TrimSpace(note.Language))
	if note.Language == "" {
		note.Language = "text"
	}
	note.Description = strings.TrimSpace(note.Description)
	note.Tags = normalizeTags(note.Tags)

	now := time.Now().UnixMilli()
	if strings.TrimSpace(note.ID) == "" {
		note.ID = newNoteID()
		note.CreatedAt = now
	}
	if note.CreatedAt == 0 {
		// Preserve existing created_at on update when caller omits it.
		var existingCreated int64
		if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM code_notes WHERE id = ?`, note.ID).Scan(&existingCreated); err == nil {
			note.CreatedAt = existingCreated
		} else {
			note.CreatedAt = now
		}
	}
	note.UpdatedAt = now

	tagsCSV := strings.Join(note.Tags, ",")
	pinnedInt := 0
	if note.Pinned {
		pinnedInt = 1
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CodeNote{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO code_notes (id, title, language, code, description, tags_csv, pinned, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			language = excluded.language,
			code = excluded.code,
			description = excluded.description,
			tags_csv = excluded.tags_csv,
			pinned = excluded.pinned,
			updated_at = excluded.updated_at
	`, note.ID, note.Title, note.Language, note.Code, note.Description, tagsCSV, pinnedInt, note.CreatedAt, note.UpdatedAt)
	if err != nil {
		return CodeNote{}, fmt.Errorf("upsert code_notes: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM code_notes_fts WHERE id = ?`, note.ID); err != nil {
		return CodeNote{}, fmt.Errorf("clear fts row: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO code_notes_fts (id, title, language, code, description, tags_csv)
		VALUES (?, ?, ?, ?, ?, ?)
	`, note.ID, note.Title, note.Language, note.Code, note.Description, strings.Join(note.Tags, " ")); err != nil {
		return CodeNote{}, fmt.Errorf("insert fts row: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return CodeNote{}, fmt.Errorf("commit note upsert: %w", err)
	}
	return note, nil
}

// Delete removes a code note from both the primary table and the FTS5 index.
func (s *NoteStore) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("note id is required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM code_notes WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete code_notes: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM code_notes_fts WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete code_notes_fts: %w", err)
	}
	return tx.Commit()
}

// TogglePin flips the pinned state of a code note and returns the updated note.
func (s *NoteStore) TogglePin(ctx context.Context, id string) (CodeNote, error) {
	note, err := s.Get(ctx, id)
	if err != nil {
		return CodeNote{}, err
	}
	note.Pinned = !note.Pinned
	return s.Upsert(ctx, note)
}

// Get fetches a single code note by ID.
func (s *NoteStore) Get(ctx context.Context, id string) (CodeNote, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, title, language, code, description, tags_csv, pinned, created_at, updated_at
		FROM code_notes
		WHERE id = ?
	`, id)
	return scanCodeNote(row)
}

// Search queries code notes using SQLite FTS5 full-text search with optional tag and language filters.
func (s *NoteStore) Search(ctx context.Context, query string, tagFilter string, languageFilter string) ([]CodeNote, error) {
	ftsQuery := buildFTS5Query(query)
	tagFilter = strings.ToLower(strings.TrimSpace(tagFilter))
	languageFilter = strings.ToLower(strings.TrimSpace(languageFilter))

	var (
		sqlBuilder strings.Builder
		args       []any
	)

	if ftsQuery != "" {
		sqlBuilder.WriteString(`
			SELECT n.id, n.title, n.language, n.code, n.description, n.tags_csv, n.pinned, n.created_at, n.updated_at
			FROM code_notes_fts
			JOIN code_notes n ON n.id = code_notes_fts.id
			WHERE code_notes_fts MATCH ?
		`)
		args = append(args, ftsQuery)
	} else {
		sqlBuilder.WriteString(`
			SELECT n.id, n.title, n.language, n.code, n.description, n.tags_csv, n.pinned, n.created_at, n.updated_at
			FROM code_notes n
			WHERE 1 = 1
		`)
	}

	if languageFilter != "" && languageFilter != "all" {
		sqlBuilder.WriteString(` AND n.language = ?`)
		args = append(args, languageFilter)
	}

	if tagFilter != "" {
		// Exact literal tag match against normalized comma-separated tags_csv (no LIKE wildcard issues).
		sqlBuilder.WriteString(` AND INSTR(',' || n.tags_csv || ',', ',' || ? || ',') > 0`)
		args = append(args, tagFilter)
	}

	if ftsQuery != "" {
		// 6 columns in code_notes_fts: id (UNINDEXED -> 0.0), title, language, code, description, tags_csv.
		sqlBuilder.WriteString(` ORDER BY n.pinned DESC, bm25(code_notes_fts, 0.0, 10.0, 4.0, 5.0, 3.0, 8.0) ASC, n.updated_at DESC LIMIT 200`)
	} else {
		sqlBuilder.WriteString(` ORDER BY n.pinned DESC, n.updated_at DESC LIMIT 200`)
	}

	rows, err := s.db.QueryContext(ctx, sqlBuilder.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("search code notes: %w", err)
	}
	defer func() { _ = rows.Close() }()

	notes := make([]CodeNote, 0)
	for rows.Next() {
		note, err := scanCodeNote(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return notes, nil
}

// ListTags returns all tags across stored code notes along with usage counts.
func (s *NoteStore) ListTags(ctx context.Context) ([]TagCount, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT tags_csv FROM code_notes WHERE tags_csv != ''`)
	if err != nil {
		return nil, fmt.Errorf("list note tags: %w", err)
	}
	defer func() { _ = rows.Close() }()

	counts := make(map[string]int)
	for rows.Next() {
		var csv string
		if err := rows.Scan(&csv); err != nil {
			return nil, err
		}
		for _, part := range strings.Split(csv, ",") {
			tag := strings.TrimSpace(part)
			if tag != "" {
				counts[tag]++
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]TagCount, 0, len(counts))
	for tag, count := range counts {
		result = append(result, TagCount{Tag: tag, Count: count})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Count != result[j].Count {
			return result[i].Count > result[j].Count
		}
		return result[i].Tag < result[j].Tag
	})
	return result, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCodeNote(scanner rowScanner) (CodeNote, error) {
	var (
		note    CodeNote
		tagsCSV string
		pinned  int
	)
	if err := scanner.Scan(
		&note.ID,
		&note.Title,
		&note.Language,
		&note.Code,
		&note.Description,
		&tagsCSV,
		&pinned,
		&note.CreatedAt,
		&note.UpdatedAt,
	); err != nil {
		return CodeNote{}, err
	}
	note.Pinned = pinned != 0
	if tagsCSV != "" {
		note.Tags = strings.Split(tagsCSV, ",")
	} else {
		note.Tags = []string{}
	}
	return note, nil
}

// buildFTS5Query converts free-form user input into a safe FTS5 prefix MATCH expression.
// Special punctuation (quotes, operators, hyphens, slashes) is neutralized and punctuation-only
// tokens (which FTS5 unicode61 tokenizes to zero terms and rejects) are skipped safely.
func buildFTS5Query(raw string) string {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return ""
	}
	tokens := make([]string, 0, len(fields))
	for _, field := range fields {
		cleaned := strings.ReplaceAll(field, `"`, "")
		cleaned = strings.TrimSpace(cleaned)
		if cleaned == "" || !hasFTS5TokenRune(cleaned) {
			continue
		}
		// Quote token so characters like '-', '/', '+', ':' are searched literally with prefix '*'.
		tokens = append(tokens, `"`+cleaned+`"*`)
	}
	return strings.Join(tokens, " AND ")
}

func hasFTS5TokenRune(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return true
		}
	}
	return false
}

func newNoteID() string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("note-%d", time.Now().UnixNano())
	}
	return "note-" + hex.EncodeToString(buf[:])
}
