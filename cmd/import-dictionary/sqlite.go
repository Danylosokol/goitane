package main

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type formType string

const (
	kanji formType = "kanji"
	kana  formType = "kana"
)

type entryWriter struct {
	insertEntry        *sql.Stmt
	insertJapaneseForm *sql.Stmt
	insertEnglishForm  *sql.Stmt
}

func buildNewDatabase(entries []dictionaryEntry, dbPath string) (err error) {
	if err := os.Remove(dbPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to remove old temp db file: %v", err)
	}

	db, err := openDB(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}

	defer func() {
		if closeErr := db.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("failed to close db connection: %v", closeErr)
		}
	}()

	fmt.Println("Connected to sqlite")

	if err := initSchema(db); err != nil {
		return fmt.Errorf("failed to initialise schma: %v", err)
	}

	fmt.Println("Words read!")

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to start transaction %w", err)
	}
	defer tx.Rollback()

	writer, err := newEntryWriter(tx)
	if err != nil {
		return err
	}

	for _, dictEntry := range entries {
		err = writer.saveEntry(dictEntry)
		if err != nil {
			return err
		}
		fmt.Printf("Entry %s is added\n", dictEntry.Word.ID)
	}
	return tx.Commit()
}

func (w entryWriter) saveEntry(entry dictionaryEntry) error {
	word := entry.Word
	err := w.saveWord(entry)
	if err != nil {
		return err
	}

	err = w.saveForms(word.Kana, kana, word.ID)
	if err != nil {
		return err
	}

	err = w.saveForms(word.Kanji, kanji, word.ID)
	if err != nil {
		return err
	}

	err = w.saveEnglishGlosses(word.Sense, word.ID)
	return err
}

func (w entryWriter) saveWord(entry dictionaryEntry) error {
	_, err := w.insertEntry.Exec(entry.Word.ID, string(entry.RawEntry))
	if err != nil {
		return fmt.Errorf("we failed to insert the value of %s entry: %w\n", entry.Word.ID, err)
	}
	return nil
}

func (w entryWriter) saveForms(forms []japaneseForm, formType formType, wordID string) error {
	for _, form := range forms {
		id := rand.Text()
		_, err := w.insertJapaneseForm.Exec(id, form.Text, formType, wordID)
		if err != nil {
			return fmt.Errorf("we failed to insert the japanese form of %s entry: %w\n", wordID, err)
		}
	}
	return nil
}

func (w entryWriter) saveEnglishGlosses(senses []sense, wordID string) error {
	for _, sense := range senses {
		for _, gloss := range sense.Gloss {
			if gloss.Lang != "eng" {
				continue
			}
			_, err := w.insertEnglishForm.Exec(wordID, gloss.Text)
			if err != nil {
				return fmt.Errorf("we failed to inser english form of %s entry: %w", wordID, err)
			}
		}
	}
	return nil
}

func openDB(dbPath string) (*sql.DB, error) {
	dsn := dbPath + "?_foreign_keys=ON"

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func initSchema(db *sql.DB) error {
	_, err := db.Exec(schema)
	return err
}

func newEntryWriter(tx *sql.Tx) (entryWriter, error) {
	insertEntry, err := tx.Prepare("INSERT INTO entries(id, entry) VALUES(?, ?)")
	if err != nil {
		return entryWriter{}, fmt.Errorf("failed to prepare insert entry statement: %w", err)
	}

	insertJapaneseForm, err := tx.Prepare("INSERT INTO japanese_forms(id, form, type, entry_id) VALUES(?, ?, ?, ?)")
	if err != nil {
		return entryWriter{}, fmt.Errorf("failed to prepare insert japanese form statement: %w", err)
	}

	insertEnglishForm, err := tx.Prepare("INSERT INTO english_forms(entry_id, gloss) VALUES(?, ?)")
	if err != nil {
		return entryWriter{}, fmt.Errorf("failed to prepare english form statement: %w", err)
	}
	entryWriter := entryWriter{
		insertEntry,
		insertJapaneseForm,
		insertEnglishForm,
	}
	return entryWriter, nil
}

const schema = `
	CREATE TABLE IF NOT EXISTS entries (
		id TEXT PRIMARY KEY NOT NULL,
		entry TEXT NOT NULL
	);
	
	CREATE TABLE IF NOT EXISTS japanese_forms (
		id TEXT PRIMARY KEY NOT NULL,
		form TEXT NOT NULL,
		type TEXT CHECK(type IN ('kanji', 'kana')) NOT NULL,
		entry_id TEXT NOT NULL,
		UNIQUE(form, type, entry_id),
		FOREIGN KEY (entry_id) REFERENCES entries(id) ON DELETE CASCADE
	);

	CREATE VIRTUAL TABLE IF NOT EXISTS english_forms USING fts5(
		entry_id UNINDEXED,
		gloss
	);
`
