package main

import (
	"fmt"
	"ofeisInfra/quant/market/kline/klineModel"
	"github.com/quant/feature-golang/indicators"
)

func main() {
	// Create sample Kline data
	klines := []*klineModel.Kline{
		{
			OpenTimeStr:   "2024-01-01 00:00:00",
			OpenTimeStamp: 1704067200000,
			EndTimeStamp:  1704067260000,
			TradeNumber:   100,
			OpenPrice:    100.0,
			HighPrice:    105.0,
			LowPrice:     98.0,
			ClosePrice:   102.0,
			Volume:       1000.0,
			Qty:          101000.0,
			TakerBuyVolume: 600.0,
			TakerBuyQty:   61200.0,
		},
		{
			OpenTimeStr:   "2024-01-01 00:01:00",
			OpenTimeStamp: 1704067260000,
			EndTimeStamp:  1704067320000,
			TradeNumber:   120,
			OpenPrice:    102.0,
			HighPrice:    108.0,
			LowPrice:     101.0,
			ClosePrice:   105.0,
			Volume:       1200.0,
			Qty:          126000.0,
			TakerBuyVolume: 700.0,
			TakerBuyQty:   73500.0,
		},
		{
			OpenTimeStr:   "2024-01-01 00:02:00",
			OpenTimeStamp: 1704067320000,
			EndTimeStamp:  1704067380000,
			TradeNumber:   90,
			OpenPrice:    105.0,
			HighPrice:    110.0,
			LowPrice:     103.0,
			ClosePrice:   108.0,
			Volume:       900.0,
			Qty:          97200.0,
			TakerBuyVolume: 500.0,
			TakerBuyQty:   54000.0,
		},
		{
			OpenTimeStr:   "2024-01-01 00:03:00",
			OpenTimeStamp: 1704067380000,
			EndTimeStamp:  1704067440000,
			TradeNumber:   80,
			OpenPrice:    108.0,
			HighPrice:    110.0,
			LowPrice:     105.0,
			ClosePrice:   106.0, // Price starts falling
			Volume:       800.0,
			Qty:          84800.0,
			TakerBuyVolume: 300.0,
			TakerBuyQty:   31800.0,
		},
		{
			OpenTimeStr:   "2024-01-01 00:04:00",
			OpenTimeStamp: 1704067440000,
			EndTimeStamp:  1704067500000,
			TradeNumber:   70,
			OpenPrice:    106.0,
			HighPrice:    108.0,
			LowPrice:     102.0,
			ClosePrice:   103.0, // Continues falling
			Volume:       700.0,
			Qty:          72100.0,
			TakerBuyVolume: 200.0,
			TakerBuyQty:   20600.0,
		},
	}

	fmt.Println("Using Kline with feature-golang indicators:")
	fmt.Println("==========================================")

	// Example 1: Using EMA with Kline
	fmt.Println("\n1. Exponential Moving Average (EMA):")
	ema, _ := indicators.NewExponentialMovingAverage(3)
	for i, kline := range klines {
		emaValue := ema.NextFromKline(kline)
		fmt.Printf("  Kline %d: Close=%.2f, EMA=%.2f\n", i+1, kline.ClosePrice, emaValue)
	}

	// Example 2: Using SMA with Kline
	fmt.Println("\n2. Simple Moving Average (SMA):")
	sma, _ := indicators.NewSimpleMovingAverage(3)
	for i, kline := range klines {
		smaValue := sma.NextFromKline(kline)
		fmt.Printf("  Kline %d: Close=%.2f, SMA=%.2f\n", i+1, kline.ClosePrice, smaValue)
	}

	// Example 3: Using DownwardMomentum with Kline
	fmt.Println("\n3. Downward Momentum:")
	dm, _ := indicators.NewDownwardMomentum(3)
	for i, kline := range klines {
		momentum := dm.NextFromKline(kline)
		reversed := dm.NextReversedFromKline(kline)
		fmt.Printf("  Kline %d: High=%.2f, Close=%.2f, Momentum=%.6f, Reversed=%.6f\n",
			i+1, kline.HighPrice, kline.ClosePrice, momentum, reversed)
	}

	// Example 4: Using DrawdownFromHigh with Kline
	fmt.Println("\n4. Drawdown From High:")
	dd, _ := indicators.NewDrawdownFromHigh(3)
	for i, kline := range klines {
		drawdown := dd.NextFromKline(kline)
		fmt.Printf("  Kline %d: High=%.2f, Close=%.2f, Drawdown=%.6f\n",
			i+1, kline.HighPrice, kline.ClosePrice, drawdown)
	}

	// Example 5: Direct access to Kline fields
	fmt.Println("\n5. Accessing Kline fields directly:")
	kline := klines[0]
	fmt.Printf("  Open: %.2f\n", kline.OpenPrice)
	fmt.Printf("  High: %.2f\n", kline.HighPrice)
	fmt.Printf("  Low: %.2f\n", kline.LowPrice)
	fmt.Printf("  Close: %.2f\n", kline.ClosePrice)
	fmt.Printf("  Volume: %.2f\n", kline.Volume)
	fmt.Printf("  Qty: %.2f\n", kline.Qty)
	fmt.Printf("  TakerBuyVolume: %.2f\n", kline.TakerBuyVolume)
	fmt.Printf("  TradeNumber: %d\n", kline.TradeNumber)
	fmt.Printf("  OpenTimeStamp: %d\n", kline.OpenTimeStamp)
}

