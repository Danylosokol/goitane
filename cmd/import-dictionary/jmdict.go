package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
)

type dictionaryEntry struct {
	Word     word
	RawEntry jsontext.Value
}

type word struct {
	ID    string      `json:"id"`
	Kanji []japaneseForm `json:"kanji"`
	Kana  []japaneseForm  `json:"kana"`
	Sense []sense     `json:"sense"`
}

type japaneseForm struct {
	Text string `json:"text"`
}

type sense struct {
	Gloss []gloss `json:"gloss"`
}

type gloss struct {
	Lang string `json:"lang"`
	Text string `json:"text"`
}

func getJMDictContent(filePath string) ([]dictionaryEntry, error) {
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	return parseJMDictEntries(fileContent)
}

func parseJMDictEntries(content []byte)([]dictionaryEntry, error){
	var dictEntries []dictionaryEntry
	var dictionary struct {
		RawEntries []jsontext.Value `json:"words"`
	}
	if err := json.Unmarshal(content, &dictionary); err != nil {
		return dictEntries, err
	}

	if len(dictionary.RawEntries) == 0 {
		return dictEntries, fmt.Errorf("There are no words provided in the file")
	}

	for _, entry := range dictionary.RawEntries {
		var word word
		if err := json.Unmarshal(entry, &word); err != nil {
			return dictEntries, err
		}

		if word.ID == "" {
			return nil, fmt.Errorf("The word ID is empty")
		}
		
		dictEntry := dictionaryEntry{
			Word:     word,
			RawEntry: entry,
		}
		dictEntries = append(dictEntries, dictEntry)
	}
	return dictEntries, nil
}
