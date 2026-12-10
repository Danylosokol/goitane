.PHONY: import-dictionary

import-dictionary:
	go run -tags sqlite_fts5 ./cmd/import-dictionary