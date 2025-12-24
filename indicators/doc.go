// Package indicators provides technical analysis indicators.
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
//	ema, _ := indicators.NewExponentialMovingAverage(3)
//	fmt.Println(ema.Next(2.0))   // 2.0
//	fmt.Println(ema.Next(5.0))   // 3.5
//	fmt.Println(ema.Next(1.0))   // 2.25
//	fmt.Println(ema.Next(6.25))  // 4.25
package indicators

