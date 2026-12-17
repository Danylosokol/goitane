package main

import (
	"fmt"
	"log"
	"os"
	"time"
)

var dbPath = "./jmdict.db"
var tempDBPath = "./jmdict-temp.db"
var dictFilePath = "./jmdict-all-3.6.2.json"

func main() {
	start := time.Now()
	dictEntries, err := getJMDictContent(dictFilePath)
	if err != nil {
		log.Fatalf("Failed to read words: %v", err)
	}
	err = buildNewDatabase(dictEntries, tempDBPath)
	if err != nil {
		log.Fatalf("Error while building new db: %v", err)
	}
	err = os.Rename(tempDBPath, dbPath)
	if err != nil {
		log.Fatalf("Failed to replace old db with a new db: %v", err)
	}
	elapsed := time.Since(start)
	fmt.Printf("Imported %d entries in %dms\n", len(dictEntries), elapsed.Milliseconds())
}
