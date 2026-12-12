package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Words struct {
	Words []Word `json:"words"`
}

type DictionaryEntry struct {
	Word     Word
	RawEntry jsontext.Value
}

type Word struct {
	Id    string      `json:"id"`
	Kanji []KanjiForm `json:"kanji"`
	Kana  []KanaForm  `json:"kana"`
	Sense []Sense     `json:"sense"`
}

type KanaForm struct {
	Text string `json:"text"`
}

type KanjiForm struct {
	Text string `json:"text"`
}

type Sense struct {
	Gloss []Gloss `json:"gloss"`
}

type Gloss struct {
	Lang string `json:"lang"`
	Text string `json:"text"`
}

var DB_PATH = "./jmdict.db"
var NEW_TEMP_DB_PATH = "./jmdict-temp.db"
var DICT_FILE_PATH = "./jmdict-all-3.6.2.json"

func main() {
	dictEntries, err := readJMDictFile()
	if err != nil {
		log.Fatalf("Failed to read words: %v", err)
	}
	err = buildNewDatabase(dictEntries)
	if err != nil {
		log.Fatalf("Error while building new db: %v", err)
	}
	err = os.Rename(NEW_TEMP_DB_PATH, DB_PATH)
	if err != nil {
		log.Fatalf("Failed to replace old db with a new db: %v", err)
	}
}

func buildNewDatabase(entries []DictionaryEntry) (err error) {
	if err := os.Remove(NEW_TEMP_DB_PATH); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("Failed to remove old temp db file: %v", err)
	}

	db, err := NewDatabase(NEW_TEMP_DB_PATH)
	if err != nil {
		return fmt.Errorf("Failed to open database: %v", err)
	}

	defer func() {
		if closeErr := db.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("Failed to close db connection: %v", closeErr)
		}
	}()

	fmt.Println("Connected to sqlite")

	if err := InitialiseSchema(db); err != nil {
		return fmt.Errorf("Failed to initialise schma: %v", err)
	}

	fmt.Println("Words read!")

	for _, dictEntry := range entries {
		word := dictEntry.Word

		_, err := db.Exec("INSERT INTO entries(id, entry) VALUES(?, ?)", word.Id, string(dictEntry.RawEntry))
		if err != nil {
			return fmt.Errorf("We failed to insert the entry value %v\n", err)
		}
		fmt.Printf("entry %s is written\n", word.Id)

		for _, kana := range word.Kana {
			kanaId := rand.Text()
			_, err := db.Exec("INSERT INTO japanese_forms(id, form, type, entry_id) VALUES(?, ?, ?, ?)", kanaId, kana.Text, "kana", word.Id)
			if err != nil {
				return fmt.Errorf("We failed to insert kana form: %v", err)
			}
		}
		fmt.Println("All kana forms are written")

		for _, kanji := range word.Kanji {
			kanjiId := rand.Text()
			_, err := db.Exec("INSERT INTO japanese_forms(id, form, type, entry_id) VALUES(?, ?, ?, ?)", kanjiId, kanji.Text, "kanji", word.Id)
			if err != nil {
				return fmt.Errorf("We failed to insert kanji form: %v", err)
			}
		}
		fmt.Println("All kanji forms are written")

		for _, sense := range word.Sense {
			for _, gloss := range sense.Gloss {
				if gloss.Lang != "eng" {
					continue
				}
				_, err := db.Exec("INSERT INTO english_forms(entry_id, gloss) VALUES(?, ?)", word.Id, gloss.Text)
				if err != nil {
					return fmt.Errorf("We failed to inser english form: %v", err)
				}
			}
		}
		fmt.Println("All english forms are written")
	}
	return err
}

func NewDatabase(dbPath string) (*sql.DB, error) {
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

func InitialiseSchema(db *sql.DB) error {
	_, err := db.Exec(schema)
	return err
}

func readJMDictFile() ([]DictionaryEntry, error) {
	var dictEntries []DictionaryEntry

	dictFile, err := os.Open(DICT_FILE_PATH)
	if err != nil {
		return dictEntries, err
	}
	defer dictFile.Close()

	byteValue, err := io.ReadAll(dictFile)

	if err != nil {
		return dictEntries, err
	}

	mbSize := len(byteValue) / 1048576
	fmt.Printf("the size of our dictionary is %vmb\n", mbSize)

	var dictionary struct {
		RawEntries []jsontext.Value `json:"words"`
	}

	if err := json.Unmarshal(byteValue, &dictionary); err != nil {
		return dictEntries, err
	}

	if len(dictionary.RawEntries) == 0 {
		return dictEntries, fmt.Errorf("There are no words provided in the %s file", DICT_FILE_PATH)
	}

	for _, entry := range dictionary.RawEntries {
		var word Word
		if err := json.Unmarshal(entry, &word); err != nil {
			return dictEntries, err
		}
		dictEntry := DictionaryEntry{
			Word:     word,
			RawEntry: entry,
		}
		dictEntries = append(dictEntries, dictEntry)
	}

	return dictEntries, nil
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
