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
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start transaction %v", err)
	}
	defer tx.Rollback()
	for _, dictEntry := range entries {
		err = saveEntry(dictEntry, tx)
		if err != nil {
			return err
		}
	}
	err = tx.Commit()
	return err
}

func saveEntry(entry DictionaryEntry, tx *sql.Tx) error {
	word := entry.Word
	err := saveWord(entry, tx)
	if err != nil {
		return err
	}
	fmt.Printf("entry %s is written\n", word.ID)

	err = saveForms(word.Kana, Kana, word.ID, tx)
	if err != nil {
		return err
	}
	fmt.Println("All kana forms are written")

	err = saveForms(word.Kanji, Kanji, word.ID, tx)
	if err != nil {
		return err
	}
	fmt.Println("All kanji forms are written")

	err = saveEnglishGlosses(word.Sense, word.ID, tx)
	fmt.Println("All english forms are written")
	return err
}

func saveWord(entry DictionaryEntry, tx *sql.Tx) error {
	_, err := tx.Exec("INSERT INTO entries(id, entry) VALUES(?, ?)", entry.Word.ID, string(entry.RawEntry))
	if err != nil {
		return fmt.Errorf("we failed to insert the entry value %v\n", err)
	}
	return nil
}

func saveForms(forms []JapaneseForm, formType FormType, wordID string, tx *sql.Tx) error {
	for _, form := range forms {
		id := rand.Text()
		_, err := tx.Exec("INSERT INTO japanese_forms(id, form, type, entry_id) VALUES(?, ?, ?, ?)", id, form.Text, formType, wordID)
		if err != nil {
			return fmt.Errorf("we failed to insert the japanese form: %v\n", err)
		}
	}
	return nil
}

func saveEnglishGlosses(senses []Sense, wordID string, tx *sql.Tx) error {
	for _, sense := range senses {
		for _, gloss := range sense.Gloss {
			if gloss.Lang != "eng" {
				continue
			}
			_, err := tx.Exec("INSERT INTO english_forms(entry_id, gloss) VALUES(?, ?)", wordID, gloss.Text)
			if err != nil {
				return fmt.Errorf("we failed to inser english form: %v", err)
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
