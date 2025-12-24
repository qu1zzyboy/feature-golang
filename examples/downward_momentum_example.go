package main

import (
	"fmt"
	"github.com/quant/feature-golang"
	"github.com/quant/feature-golang/indicators"
)

func main() {
	// Create a downward momentum indicator with 10-minute trend window
	dm, err := indicators.NewDownwardMomentum(10)
	if err != nil {
		panic(err)
	}

	// Simulate some price data
	prices := []struct {
		high  float64
		close float64
	}{
		{100.0, 100.0},
		{105.0, 102.0},
		{108.0, 105.0},
		{110.0, 108.0},
		{112.0, 110.0},
		{110.0, 108.0}, // Price starts falling
		{108.0, 105.0}, // Continues falling
		{105.0, 102.0}, // Continues falling
		{103.0, 100.0}, // Continues falling
	}

	fmt.Println("Downward Momentum Calculation:")
	fmt.Println("==============================")
	for i, p := range prices {
		momentum := dm.Next(p.high, p.close)
		reversed := dm.NextReversed(p.high, p.close)
		fmt.Printf("Step %d: High=%.2f, Close=%.2f, Momentum=%.6f, Reversed=%.6f\n",
			i+1, p.high, p.close, momentum, reversed)
	}

	fmt.Println("\nUsing DataItem:")
	fmt.Println("===============")
	dm.Reset()

	// Create DataItems and use them
	for i, p := range prices {
		item, _ := feature.Builder().
			Open(p.close - 1.0).
			High(p.high).
			Low(p.close - 2.0).
			Close(p.close).
			Volume(1000.0).
			Build()

		momentum := dm.NextFromDataItem(item)
		fmt.Printf("Step %d: Momentum=%.6f\n", i+1, momentum)
	}
}


