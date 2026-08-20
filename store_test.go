package main

import (
	"path/filepath"
	"testing"
)

func TestStorePutGetAndReplace(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "vectors.jsonl"))
	if err := store.Put("a", []float64{1, 0}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put("b", []float64{0, 1}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put("a", []float64{0.5, 0.5}); err != nil {
		t.Fatal(err)
	}
	rec, ok, err := store.Get("a")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("record a not found")
	}
	if len(rec.Vector) != 2 || rec.Vector[0] != 0.5 || rec.Vector[1] != 0.5 {
		t.Fatalf("record vector = %v", rec.Vector)
	}
	all, err := store.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("record count = %d, want 2", len(all))
	}
}

func TestStoreSearchOrder(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "vectors.jsonl"))
	if err := store.Put("alpha", []float64{1, 0}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put("beta", []float64{0.8, 0.6}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put("gamma", []float64{0, 1}); err != nil {
		t.Fatal(err)
	}
	matches, err := store.Search([]float64{1, 0}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 2 {
		t.Fatalf("match count = %d, want 2", len(matches))
	}
	if matches[0].ID != "alpha" || matches[1].ID != "beta" {
		t.Fatalf("match order = %v", matches)
	}
}

func TestStoreDimensionMismatch(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "vectors.jsonl"))
	if err := store.Put("a", []float64{1, 0}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put("b", []float64{1, 0, 0}); err == nil {
		t.Fatal("dimension mismatch should fail")
	}
}
