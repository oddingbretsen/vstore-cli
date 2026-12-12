package main

import (
	"math"
	"testing"
)

func TestCosine(t *testing.T) {
	score, err := cosine([]float64{1, 0}, []float64{0, 1})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(score) > 1e-9 {
		t.Fatalf("orthogonal score = %v, want 0", score)
	}
	score, err = cosine([]float64{1, 0}, []float64{1, 1})
	if err != nil {
		t.Fatal(err)
	}
	want := 1 / math.Sqrt2
	if math.Abs(score-want) > 1e-9 {
		t.Fatalf("score = %v, want %v", score, want)
	}
}

func TestCosineZeroVector(t *testing.T) {
	score, err := cosine([]float64{0, 0}, []float64{1, 0})
	if err != nil {
		t.Fatal(err)
	}
	if score != 0 {
		t.Fatalf("zero vector score = %v, want 0", score)
	}
}

func TestCosineDimensionMismatch(t *testing.T) {
	if _, err := cosine([]float64{1, 0}, []float64{1}); err == nil {
		t.Fatal("dimension mismatch should fail")
	}
}

func TestParseVectorJSON(t *testing.T) {
	vec, err := parseVectorJSON([]byte("[1, 2.5]"))
	if err != nil {
		t.Fatal(err)
	}
	if len(vec) != 2 || vec[1] != 2.5 {
		t.Fatalf("parsed vector = %v", vec)
	}
	if _, err := parseVectorJSON([]byte("[]")); err == nil {
		t.Fatal("empty vector should fail")
	}
}
