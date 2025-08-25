package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	trimmedmean "github.com/davidmh115/week9assignment" // import package
)

func main() {
	rand.Seed(time.Now().UnixNano())

	// Generate 100 random integers (converted to float64)
	ints := make([]float64, 100)
	for i := 0; i < 100; i++ {
		ints[i] = float64(rand.Intn(1000)) // random ints 0–999
	}

	// Generate 100 random floats
	floats := make([]float64, 100)
	for i := 0; i < 100; i++ {
		floats[i] = rand.Float64() * 100.0 // random floats 0–100
	}

	// Compute symmetric trimmed mean with 5% trimming
	intTrimmed, err := trimmedmean.TrimmedMean(ints, 0.05)
	if err != nil {
		log.Fatalf("error computing trimmed mean for ints: %v", err)
	}

	floatTrimmed, err := trimmedmean.TrimmedMean(floats, 0.05)
	if err != nil {
		log.Fatalf("error computing trimmed mean for floats: %v", err)
	}

	// Display results
	fmt.Println("Symmetric 5% Trimmed Mean Results")
	fmt.Printf("Integers (100 samples): %.4f\n", intTrimmed)
	fmt.Printf("Floats   (100 samples): %.4f\n", floatTrimmed)

}
