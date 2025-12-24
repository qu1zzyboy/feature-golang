package indicators

import (
	"ofeisInfra/quant/market/kline/klineModel"

	"github.com/quant/feature-golang"
)

// DrawdownFromHigh represents the drawdown from the rolling maximum high price.
//
// It calculates the percentage decline from the highest price in a rolling window.
// Formula: (high_max - close) / (high_max + epsilon)
//
// This indicator is composed of:
//   - RollingMax: to track the maximum high price over a window
//
// Parameters:
//   - windowSize: size of the rolling window for maximum high (must be > 0)
//   - epsilon: small value to avoid division by zero (default: 1e-10)
type DrawdownFromHigh struct {
	windowSize int
	epsilon    float64
	rollingMax *RollingMax
	current    float64 // current drawdown value
}

// NewDrawdownFromHigh creates a new DrawdownFromHigh indicator.
// Returns an error if windowSize is 0.
func NewDrawdownFromHigh(windowSize int) (*DrawdownFromHigh, error) {
	return NewDrawdownFromHighWithEpsilon(windowSize, 1e-10)
}

// NewDrawdownFromHighWithEpsilon creates a new DrawdownFromHigh indicator with custom epsilon.
func NewDrawdownFromHighWithEpsilon(windowSize int, epsilon float64) (*DrawdownFromHigh, error) {
	if windowSize <= 0 {
		return nil, feature.NewInvalidParameterError("windowSize must be greater than 0")
	}

	rollingMax, err := NewRollingMax(windowSize)
	if err != nil {
		return nil, err
	}

	return &DrawdownFromHigh{
		windowSize: windowSize,
		epsilon:    epsilon,
		rollingMax: rollingMax,
		current:    0.0,
	}, nil
}

// Next calculates the drawdown from high using High and Close prices.
func (dd *DrawdownFromHigh) Next(high, close float64) float64 {
	highMax := dd.rollingMax.Next(high)
	if highMax <= 0 {
		dd.current = 0.0
		return 0.0
	}
	dd.current = (highMax - close) / (highMax + dd.epsilon)
	return dd.current
}

// NextFromDataItem calculates the drawdown from high from a DataItem.
func (dd *DrawdownFromHigh) NextFromDataItem(item feature.DataItemAccessor) float64 {
	return dd.Next(item.High(), item.Close())
}

// NextFromKline calculates the drawdown from high from a Kline.
func (dd *DrawdownFromHigh) NextFromKline(kline *klineModel.Kline) float64 {
	return dd.Next(kline.HighPrice, kline.ClosePrice)
}

// Period returns the window size used by the indicator.
func (dd *DrawdownFromHigh) Period() int {
	return dd.windowSize
}

// Reset resets the indicator to its initial state.
func (dd *DrawdownFromHigh) Reset() {
	dd.rollingMax.Reset()
	dd.current = 0.0
}

// Value returns the current drawdown from high value.
func (dd *DrawdownFromHigh) Value() float64 {
	return dd.current
}
