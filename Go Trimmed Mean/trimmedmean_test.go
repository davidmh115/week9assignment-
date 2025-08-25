package trimmedmean

import (
	"math"
	"testing"
)

func floatEquals(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestTrimmedMean_Symmetric(t *testing.T) {
	data := []float64{1, 2, 3, 4, 5, 100}
	mean, err := TrimmedMean(data, 0.2) // symmetric 20% trim
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Sorted: [1, 2, 3, 4, 5, 100]
	// Remove lowest 20% (1 value: 1), highest 20% (1 value: 100)
	// Remaining: [2, 3, 4, 5] -> mean = 3.5
	expected := 3.5
	if !floatEquals(mean, expected, 1e-9) {
		t.Errorf("got %v, expected %v", mean, expected)
	}
}

func TestTrimmedMean_Asymmetric(t *testing.T) {
	data := []float64{10, 20, 30, 40, 50}
	mean, err := TrimmedMean(data, 0.2, 0.4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Sorted: [10, 20, 30, 40, 50]
	// Remove lowest 20% (1 value: 10), highest 40% (2 values: 40, 50)
	// Remaining: [20, 30] -> mean = 25
	expected := 25.0
	if !floatEquals(mean, expected, 1e-9) {
		t.Errorf("got %v, expected %v", mean, expected)
	}
}

func TestTrimmedMean_NoTrim(t *testing.T) {
	data := []float64{5, 10, 15}
	mean, err := TrimmedMean(data) // no trim
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := 10.0
	if !floatEquals(mean, expected, 1e-9) {
		t.Errorf("got %v, expected %v", mean, expected)
	}
}

func TestTrimmedMean_Errors(t *testing.T) {
	_, err := TrimmedMean([]float64{})
	if err == nil {
		t.Error("expected error for empty slice")
	}

	_, err = TrimmedMean([]float64{1, 2, 3}, -0.1)
	if err == nil {
		t.Error("expected error for negative trim")
	}

	_, err = TrimmedMean([]float64{1, 2, 3}, 0.5, 0.6)
	if err == nil {
		t.Error("expected error for trim > 0.5")
	}

	_, err = TrimmedMean([]float64{1, 2}, 0.5, 0.5)
	if err == nil {
		t.Error("expected error when trimming removes all data")
	}
}
