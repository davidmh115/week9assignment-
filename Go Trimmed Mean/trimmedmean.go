package trimmedmean

import (
	"errors"
	"sort"
)

// TrimmedMean computes the trimmed mean of a slice of float64 numbers
func TrimmedMean(data []float64, trims ...float64) (float64, error) {
	// Check input slice
	if len(data) == 0 {
		return 0, errors.New("data slice is empty")
	}

	// Determine trimming proportions
	var lowTrim, highTrim float64
	switch len(trims) {
	case 0:
		// No trimming
		lowTrim, highTrim = 0.0, 0.0
	case 1:
		// Symmetric trimming
		lowTrim, highTrim = trims[0], trims[0]
	case 2:
		// Asymmetric trimming
		lowTrim, highTrim = trims[0], trims[1]
	default:
		return 0, errors.New("too many trim arguments, provide at most two")
	}

	// Validate trim proportions
	if lowTrim < 0 || highTrim < 0 || lowTrim > 0.5 || highTrim > 0.5 {
		return 0, errors.New("trim proportions must be between 0.0 and 0.5")
	}

	// Sort a copy of the data to avoid modifying the original slice
	sorted := make([]float64, len(data))
	copy(sorted, data)
	sort.Float64s(sorted)

	// Calculate trimming indexes
	n := len(sorted)
	lowCount := int(float64(n) * lowTrim)
	highCount := int(float64(n) * highTrim)

	// Ensure there are elements left after trimming
	if lowCount+highCount >= n {
		return 0, errors.New("trimming removed all data")
	}

	trimmed := sorted[lowCount : n-highCount]

	// Compute mean
	sum := 0.0
	for _, v := range trimmed {
		sum += v
	}
	mean := sum / float64(len(trimmed))

	return mean, nil
}
