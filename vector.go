package main

import (
	"encoding/json"
	"errors"
	"math"
)

var errDimension = errors.New("vector dimensions do not match")

func cosine(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, errDimension
	}
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0, nil
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb)), nil
}

func parseVectorJSON(data []byte) ([]float64, error) {
	var vec []float64
	if err := json.Unmarshal(data, &vec); err != nil {
		return nil, err
	}
	if len(vec) == 0 {
		return nil, errors.New("vector is empty")
	}
	for _, v := range vec {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, errors.New("vector contains non-finite value")
		}
	}
	return vec, nil
}
