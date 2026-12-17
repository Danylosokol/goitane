package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type FormType string

const (
	Kanji FormType = "kanji"
	Kana  FormType = "kana"
)

type EntryWriter struct {
	tx                 *sql.Tx
	insertEntry        *sql.Stmt
	insertJapaneseForm *sql.Stmt
	insertEnglishForm  *sql.Stmt
}

func buildNewDatabase(entries []DictionaryEntry, dbPath string) (err error) {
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

	writer, err := buildEntryWriter(db)
	if err != nil {
		return err
	}
	defer writer.tx.Rollback()
	defer writer.insertEntry.Close()
	defer writer.insertJapaneseForm.Close()
	defer writer.insertEnglishForm.Close()

	for _, dictEntry := range entries {
		err = saveEntry(dictEntry, writer)
		if err != nil {
			return err
		}
		fmt.Printf("Entry %s is added\n", dictEntry.Word.ID)
	}
	return writer.tx.Commit()
}

func buildEntryWriter(db *sql.DB) (EntryWriter, error) {
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return EntryWriter{}, fmt.Errorf("failed to start transaction %v", err)
	}

	insertEntry, err := tx.Prepare("INSERT INTO entries(id, entry) VALUES(?, ?)")
	if err != nil {
		return EntryWriter{}, fmt.Errorf("failed to prepare insert entry statement: %w", err)
	}

	insertJapaneseForm, err := tx.Prepare("INSERT INTO japanese_forms(id, form, type, entry_id) VALUES(?, ?, ?, ?)")
	if err != nil {
		return EntryWriter{}, fmt.Errorf("failed to prepare insert japanese form statement: %w", err)
	}

	insertEnglishForm, err := tx.Prepare("INSERT INTO english_forms(entry_id, gloss) VALUES(?, ?)")
	if err != nil {
		return EntryWriter{}, fmt.Errorf("failed to prepare english form statement: %w", err)
	}
	entryWriter := EntryWriter{
		tx,
		insertEntry,
		insertJapaneseForm,
		insertEnglishForm,
	}
	return entryWriter, nil
}

func saveEntry(entry DictionaryEntry, writer EntryWriter) error {
	word := entry.Word
	err := writer.saveWord(entry)
	if err != nil {
		return err
	}

	err = writer.saveForms(word.Kana, Kana, word.ID)
	if err != nil {
		return err
	}

	err = writer.saveForms(word.Kanji, Kanji, word.ID)
	if err != nil {
		return err
	}

	err = writer.saveEnglishGlosses(word.Sense, word.ID)
	return err
}

func (writer EntryWriter) saveWord(entry DictionaryEntry) error {
	_, err := writer.insertEntry.Exec(entry.Word.ID, string(entry.RawEntry))
	if err != nil {
		return fmt.Errorf("we failed to insert the value of %s entry: %w\n", entry.Word.ID, err)
	}
	return nil
}

func (writer EntryWriter) saveForms(forms []JapaneseForm, formType FormType, wordID string) error {
	for _, form := range forms {
		id := rand.Text()
		_, err := writer.insertJapaneseForm.Exec(id, form.Text, formType, wordID)
		if err != nil {
			return fmt.Errorf("we failed to insert the japanese form of %s entry: %w\n", wordID, err)
		}
	}
	return nil
}

func (writer EntryWriter) saveEnglishGlosses(senses []Sense, wordID string) error {
	for _, sense := range senses {
		for _, gloss := range sense.Gloss {
			if gloss.Lang != "eng" {
				continue
			}
			_, err := writer.insertEnglishForm.Exec(wordID, gloss.Text)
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
