package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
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

func getJMDictContent(filePath string) ([]DictionaryEntry, error) {
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	return parseJMDictEntries(fileContent)
}

func parseJMDictEntries(content []byte)([]DictionaryEntry, error){
	var dictEntries []DictionaryEntry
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
		var word Word
		if err := json.Unmarshal(entry, &word); err != nil {
			return dictEntries, err
		}

		if word.Id == "" {
			return nil, fmt.Errorf("The word ID is empty")
		}
		
		dictEntry := DictionaryEntry{
			Word:     word,
			RawEntry: entry,
		}
		dictEntries = append(dictEntries, dictEntry)
	}
	return dictEntries, nil
}
