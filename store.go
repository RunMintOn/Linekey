package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	_ "modernc.org/sqlite"
)

type Phrase struct {
	ID                any     `json:"id"`
	Phrase            string  `json:"phrase"`
	ExpandedText      string  `json:"expanded_text"`
	Type              string  `json:"type"`
	ShortID           string  `json:"short_id"`
	UsageCount        int     `json:"usageCount"`
	DateAdd           string  `json:"dateAdd"`
	DateModified      *string `json:"dateModified"`
	DateLastUsed      string  `json:"dateLastUsed"`
	CategoryID        *int64  `json:"category_id"`
	Status            string  `json:"status"`
	Note              string  `json:"note"`
	Translation       string  `json:"translation"`
	TranslationSource string  `json:"translation_source"`
	IsSkill           bool    `json:"isSkill,omitempty"`
	SkillName         string  `json:"skillName,omitempty"`
	FilePath          string  `json:"filePath,omitempty"`
	Mismatch          bool    `json:"mismatch,omitempty"`
}

type Category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Catalogue struct {
	Categories []Category `json:"categories"`
	Phrases    []Phrase   `json:"phrases"`
}

type Store struct {
	db    *sql.DB
	fresh bool
}

func shortID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)[:7]
}

func openStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.initialize(path); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) initialize(path string) error {
	var exists int
	if err := s.db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name='phrases'").Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		s.fresh = true
		_, err := s.db.Exec(`
			CREATE TABLE categories (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE);
			CREATE TABLE phrases (
				id INTEGER PRIMARY KEY AUTOINCREMENT, phrase TEXT, expanded_text TEXT,
				type TEXT DEFAULT 'plain', short_id TEXT UNIQUE, usageCount INTEGER DEFAULT 0,
				dateAdd DATETIME DEFAULT CURRENT_TIMESTAMP, dateModified DATETIME, dateLastUsed DATETIME DEFAULT CURRENT_TIMESTAMP,
				category_id INTEGER REFERENCES categories(id) ON DELETE SET NULL,
				status TEXT NOT NULL DEFAULT 'stable', note TEXT NOT NULL DEFAULT '',
				translation TEXT NOT NULL DEFAULT '', translation_source TEXT NOT NULL DEFAULT '');
			CREATE TABLE schema_version (version INTEGER PRIMARY KEY);
			INSERT INTO schema_version VALUES (5);`)
		return err
	}
	rows, err := s.db.Query("PRAGMA table_info(phrases)")
	if err != nil {
		return err
	}
	columns := map[string]bool{}
	for rows.Next() {
		var cid, notNull, pk int
		var name, typ string
		var def any
		if err := rows.Scan(&cid, &name, &typ, &notNull, &def, &pk); err != nil {
			rows.Close()
			return err
		}
		columns[name] = true
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	legacy := !(columns["type"] && columns["short_id"] && columns["category_id"] && columns["status"] && columns["note"])
	if !legacy && columns["dateModified"] && columns["translation"] && columns["translation_source"] {
		return nil
	}
	// Keep the existing upgrade backup, not a per-launch copy.
	if legacy {
		if _, err := s.db.Exec("VACUUM INTO ?", path+".pre-mygo.sqlite"); err != nil {
			return err
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, column := range []struct{ name, definition string }{
		{"type", "TEXT DEFAULT 'plain'"},
		{"short_id", "TEXT"},
		{"category_id", "INTEGER REFERENCES categories(id) ON DELETE SET NULL"},
		{"status", "TEXT NOT NULL DEFAULT 'stable'"},
		{"note", "TEXT NOT NULL DEFAULT ''"},
		{"dateModified", "DATETIME"},
		{"translation", "TEXT NOT NULL DEFAULT ''"},
		{"translation_source", "TEXT NOT NULL DEFAULT ''"},
	} {
		if !columns[column.name] {
			if _, err := tx.Exec("ALTER TABLE phrases ADD COLUMN " + column.name + " " + column.definition); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(`
		UPDATE phrases SET short_id = substr(lower(hex(randomblob(8))),1,7) WHERE short_id IS NULL;
		CREATE UNIQUE INDEX IF NOT EXISTS idx_phrases_short_id ON phrases(short_id);
		CREATE TABLE IF NOT EXISTS categories (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE);
		CREATE TABLE IF NOT EXISTS schema_version (version INTEGER PRIMARY KEY);
		INSERT OR REPLACE INTO schema_version VALUES (5);`); err != nil {
		return err
	}
	return tx.Commit()
}

const phraseColumns = `id, phrase, expanded_text, COALESCE(type,'plain'), COALESCE(short_id,''),
	COALESCE(usageCount,0), COALESCE(CAST(dateAdd AS TEXT),''), CAST(dateModified AS TEXT), COALESCE(CAST(dateLastUsed AS TEXT),''),
	category_id, COALESCE(status,'stable'), COALESCE(note,''), translation, translation_source`

func (s *Store) phrases(where string, args ...any) ([]Phrase, error) {
	rows, err := s.db.Query("SELECT "+phraseColumns+" FROM phrases "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Phrase{}
	for rows.Next() {
		var p Phrase
		var id int64
		if err := rows.Scan(&id, &p.Phrase, &p.ExpandedText, &p.Type, &p.ShortID,
			&p.UsageCount, &p.DateAdd, &p.DateModified, &p.DateLastUsed, &p.CategoryID, &p.Status, &p.Note,
			&p.Translation, &p.TranslationSource); err != nil {
			return nil, err
		}
		p.ID = id
		result = append(result, p)
	}
	return result, rows.Err()
}

func (s *Store) List() (Catalogue, error) {
	result := Catalogue{Categories: []Category{}}
	rows, err := s.db.Query("SELECT id, name FROM categories ORDER BY name COLLATE NOCASE")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			rows.Close()
			return result, err
		}
		result.Categories = append(result.Categories, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	result.Phrases, err = s.phrases("ORDER BY phrase COLLATE NOCASE")
	return result, err
}

func (s *Store) Find(column string, value any) (Phrase, error) {
	ps, err := s.phrases("WHERE "+column+" = ?", value)
	if err != nil {
		return Phrase{}, err
	}
	if len(ps) == 0 {
		return Phrase{}, sql.ErrNoRows
	}
	return ps[0], nil
}

var phraseReference = regexp.MustCompile(`(?i)\{\{phrase:([a-z0-9]{7})\}\}`)

var errDuplicatePhrase = errors.New("Phrase already exists")

func (s *Store) Save(p Phrase) (int64, error) {
	p.Phrase = strings.TrimSpace(p.Phrase)
	if p.Phrase == "" {
		return 0, errors.New("Phrase name required")
	}
	if !contains([]string{"plain", "markdown", "mdwysiwyg", "html"}, p.Type) ||
		!contains([]string{"stable", "iterating", "archived"}, p.Status) {
		return 0, errors.New("Invalid phrase")
	}
	var duplicates int
	if err := s.db.QueryRow("SELECT count(*) FROM phrases WHERE phrase=? AND id!=COALESCE(?,-1)", p.Phrase, p.ID).Scan(&duplicates); err != nil {
		return 0, err
	}
	if duplicates > 0 {
		return 0, errDuplicatePhrase
	}
	if p.ID == nil {
		result, err := s.db.Exec(`INSERT INTO phrases (phrase,expanded_text,type,short_id,category_id,status,note,translation,translation_source,dateModified) VALUES (?,?,?,?,?,?,?,?,?,CURRENT_TIMESTAMP)`,
			p.Phrase, p.ExpandedText, p.Type, shortID(), p.CategoryID, p.Status, p.Note, p.Translation, p.TranslationSource)
		if err != nil {
			return 0, err
		}
		return result.LastInsertId()
	}
	current, err := s.Find("id", p.ID)
	if err != nil {
		return 0, err
	}
	for _, match := range phraseReference.FindAllStringSubmatchIndex(p.ExpandedText, -1) {
		if match[0] > 0 && p.ExpandedText[match[0]-1] == '\\' {
			continue
		}
		if strings.EqualFold(p.ExpandedText[match[2]:match[3]], current.ShortID) {
			return 0, errors.New("A phrase cannot reference itself")
		}
	}
	_, err = s.db.Exec(`UPDATE phrases SET phrase=?,expanded_text=?,type=?,category_id=?,status=?,note=?,translation=?,translation_source=?,dateModified=CURRENT_TIMESTAMP WHERE id=?`,
		p.Phrase, p.ExpandedText, p.Type, p.CategoryID, p.Status, p.Note, p.Translation, p.TranslationSource, p.ID)
	return current.ID.(int64), err
}

func (s *Store) Duplicate(id any, prefix string) (Phrase, error) {
	p, err := s.Find("id", id)
	if err != nil {
		return p, err
	}
	base := prefix + " " + p.Phrase
	p.Phrase = base
	for i := 2; ; i++ {
		var count int
		if err := s.db.QueryRow("SELECT count(*) FROM phrases WHERE phrase=?", p.Phrase).Scan(&count); err != nil {
			return p, err
		}
		if count == 0 {
			break
		}
		p.Phrase = fmt.Sprintf("%s (%d)", base, i)
	}
	p.ID, p.CategoryID, p.Status, p.Note = nil, nil, "iterating", ""
	newID, err := s.Save(p)
	if err != nil {
		return p, err
	}
	return s.Find("id", newID)
}

func (s *Store) Delete(id any) error {
	_, err := s.db.Exec("DELETE FROM phrases WHERE id=?", id)
	return err
}

func (s *Store) Increment(id any) error {
	_, err := s.db.Exec("UPDATE phrases SET usageCount=COALESCE(usageCount,0)+1,dateLastUsed=CURRENT_TIMESTAMP WHERE id=?", id)
	return err
}

func (s *Store) AddCategory(name string) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, errors.New("Category name required")
	}
	result, err := s.db.Exec("INSERT INTO categories(name) VALUES (?)", name)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) DeleteCategory(id any) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("UPDATE phrases SET category_id=NULL,dateModified=CURRENT_TIMESTAMP WHERE category_id=?", id); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM categories WHERE id=?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}

func profileDirectory() (string, error) {
	if profile := os.Getenv("CARET_PROFILE"); profile != "" {
		return profile, nil
	}
	base, err := os.UserConfigDir()
	if previewBuild {
		return filepath.Join(base, "caret-native-preview"), err
	}
	return filepath.Join(base, "caret"), err
}
