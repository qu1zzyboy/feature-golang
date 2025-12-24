# Technical Analysis for Go (feature-golang)

Technical analysis library for Go, inspired by [ta-rs](https://github.com/greyblake/ta-rs).

This library provides a number of technical indicators that can be used to build trading strategies for stock markets, futures, forex, cryptocurrencies, etc.

## Getting Started

```bash
go get github.com/quant/feature-golang
```

## Basic Ideas

Every indicator is implemented as a data structure with fields that define parameters and state.

Every indicator implements the following interfaces:
- `Next<T>` - to feed and get the next value
- `Reset` - to reset an indicator
- `Period` - to get the period used by the indicator

## Example

```go
package main

import (
    "fmt"
    "github.com/quant/feature-golang/indicators"
)

func main() {
    ema := indicators.NewExponentialMovingAverage(3)
    
    fmt.Println(ema.Next(2.0))   // 2.0
    fmt.Println(ema.Next(5.0))   // 3.5
    fmt.Println(ema.Next(1.0))   // 2.25
    fmt.Println(ema.Next(6.25))  // 4.25
}
```

## List of Indicators

### Trend
- Exponential Moving Average (EMA)
- Simple Moving Average (SMA)
- Weighted Moving Average (WMA)

### Oscillators
- Relative Strength Index (RSI)
- Fast Stochastic
- Slow Stochastic
- Moving Average Convergence Divergence (MACD)
- Percentage Price Oscillator (PPO)
- Commodity Channel Index (CCI)
- Money Flow Index (MFI)

### Other
- Standard Deviation (SD)
- Mean Absolute Deviation (MAD)
- Bollinger Bands (BB)
- Average True Range (ATR)
- And more...

## License

MIT

