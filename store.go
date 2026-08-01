package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Record struct {
	ID     string    `json:"id"`
	Vector []float64 `json:"vector"`
}

type Match struct {
	ID    string
	Score float64
}

type Store struct {
	path string
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (s *Store) load() ([]Record, error) {
	file, err := os.Open(s.path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var records []Record
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var rec Record
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			return nil, fmt.Errorf("read store: %w", err)
		}
		if rec.ID == "" || len(rec.Vector) == 0 {
			return nil, fmt.Errorf("read store: invalid record")
		}
		records = append(records, rec)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

func (s *Store) writeAll(records []Record) error {
	if dir := filepath.Dir(s.path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	file, err := os.Create(s.path)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := bufio.NewWriter(file)
	enc := json.NewEncoder(writer)
	for _, rec := range records {
		if err := enc.Encode(rec); err != nil {
			return err
		}
	}
	return writer.Flush()
}

func (s *Store) Put(id string, vec []float64) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("id is empty")
	}
	records, err := s.load()
	if err != nil {
		return err
	}
	dim := len(vec)
	for i, rec := range records {
		if len(rec.Vector) != dim {
			return fmt.Errorf("dimension mismatch: stored vector has %d values", len(rec.Vector))
		}
		if rec.ID == id {
			records[i].Vector = append([]float64(nil), vec...)
			return s.writeAll(records)
		}
	}
	records = append(records, Record{ID: id, Vector: append([]float64(nil), vec...)})
	return s.writeAll(records)
}

func (s *Store) Get(id string) (Record, bool, error) {
	records, err := s.load()
	if err != nil {
		return Record{}, false, err
	}
	for _, rec := range records {
		if rec.ID == id {
			return rec, true, nil
		}
	}
	return Record{}, false, nil
}

func (s *Store) All() ([]Record, error) {
	return s.load()
}

func (s *Store) Search(vec []float64, limit int) ([]Match, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("limit must be positive")
	}
	records, err := s.load()
	if err != nil {
		return nil, err
	}
	matches := make([]Match, 0, len(records))
	for _, rec := range records {
		score, err := cosine(vec, rec.Vector)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", rec.ID, err)
		}
		matches = append(matches, Match{ID: rec.ID, Score: score})
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score == matches[j].Score {
			return matches[i].ID < matches[j].ID
		}
		return matches[i].Score > matches[j].Score
	})
	if len(matches) > limit {
		matches = matches[:limit]
	}
	return matches, nil
}
