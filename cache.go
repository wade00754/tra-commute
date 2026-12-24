package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (t *tdx) filename(key string) string { return filepath.Join(t.cacheDir, "tra-"+key+".json") }

func (t *tdx) load(key string) []leg {
	b, err := os.ReadFile(t.filename(key))
	if err != nil {
		return nil
	}
	var data timetable
	if json.Unmarshal(b, &data) != nil {
		return nil
	}
	rows, _ := parse(data)
	return rows
}

// Publish only complete, successfully parsed timetables. Never persist credentials.
func (t *tdx) save(key string, data timetable) {
	if err := t.writeSnapshot(key, data); err != nil {
		log.Printf("timetable cache unavailable: %v", err)
	}
}
func (t *tdx) writeSnapshot(key string, data timetable) error {
	if err := os.MkdirAll(t.cacheDir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(t.cacheDir, ".tra-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), t.filename(key))
}
func (t *tdx) prune(today string) {
	for k := range t.cache {
		if k < today {
			delete(t.cache, k)
		}
	}
	if t.cacheDir == "" {
		return
	}
	entries, _ := os.ReadDir(t.cacheDir)
	for _, e := range entries {
		k := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "tra-"), ".json")
		if _, err := time.Parse(time.DateOnly, k); err == nil && k < today && e.Name() == "tra-"+k+".json" && e.Type().IsRegular() {
			if err := os.Remove(t.filename(k)); err != nil {
				log.Print(err)
			}
		}
	}
}
