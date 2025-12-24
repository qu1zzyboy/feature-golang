// Package feature provides a technical analysis library for Go.
//
// It provides a number of technical indicators that can be used to build trading strategies
// for stock markets, futures, forex, cryptocurrencies, etc.
//
// Every indicator is implemented as a data structure with fields that define parameters and state.
//
// Every indicator implements the following interfaces:
//   - Next<T> - to feed and get the next value
//   - Reset - to reset an indicator
//   - Period - to get the period used by the indicator
//
// Example:
//
//	import (
//	    "github.com/quant/feature-golang"
//	    "github.com/quant/feature-golang/indicators"
//	)
//
//	ema, _ := indicators.NewExponentialMovingAverage(3)
//	fmt.Println(ema.Next(2.0))   // 2.0
//	fmt.Println(ema.Next(5.0))   // 3.5
package feature

