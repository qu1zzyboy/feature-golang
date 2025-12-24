package main

import (
	"fmt"
	"github.com/quant/feature-golang"
	"github.com/quant/feature-golang/indicators"
)

func main() {
	// Create a DataItem using the builder pattern
	item, err := feature.Builder().
		Open(20.0).
		High(25.0).
		Low(15.0).
		Close(21.0).
		Volume(7500.0).
		Qav(1000.0).
		Tbbav(500.0).
		Tbqav(100.0).
		Not(150).
		Timestamp(1672531200).
		Build()

	if err != nil {
		panic(err)
	}

	fmt.Printf("Open: %.2f\n", item.Open())
	fmt.Printf("High: %.2f\n", item.High())
	fmt.Printf("Low: %.2f\n", item.Low())
	fmt.Printf("Close: %.2f\n", item.Close())
	fmt.Printf("Volume: %.2f\n", item.Volume())

	if item.Qav() != nil {
		fmt.Printf("Qav: %.2f\n", *item.Qav())
	}

	// Use DataItem with an indicator
	ema, _ := indicators.NewExponentialMovingAverage(3)
	fmt.Printf("\nEMA from DataItem: %.2f\n", ema.NextFromDataItem(item))
}

