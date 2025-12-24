package main

import (
	"fmt"
	"github.com/quant/feature-golang/indicators"
)

func main() {
	// Create a new EMA with period 3
	ema, err := indicators.NewExponentialMovingAverage(3)
	if err != nil {
		panic(err)
	}

	// Feed some values
	fmt.Printf("EMA(2.0) = %.2f\n", ema.Next(2.0))   // 2.0
	fmt.Printf("EMA(5.0) = %.2f\n", ema.Next(5.0))   // 3.5
	fmt.Printf("EMA(1.0) = %.2f\n", ema.Next(1.0))   // 2.25
	fmt.Printf("EMA(6.25) = %.2f\n", ema.Next(6.25)) // 4.25

	// Reset and start over
	ema.Reset()
	fmt.Printf("\nAfter reset:\n")
	fmt.Printf("EMA(10.0) = %.2f\n", ema.Next(10.0)) // 10.0
}

