package indicators

import (
	"ofeisInfra/quant/market/kline/klineModel"

	"github.com/quant/feature-golang"
)

// SimpleMovingAverage represents a simple moving average (SMA).
//
// It is calculated by summing up the last N values and dividing by N.
//
// Parameters:
//   - period: number of periods (must be > 0)
type SimpleMovingAverage struct {
	period int
	values []float64
	sum    float64
}

// NewSimpleMovingAverage creates a new SimpleMovingAverage indicator.
// Returns an error if period is 0.
func NewSimpleMovingAverage(period int) (*SimpleMovingAverage, error) {
	if period <= 0 {
		return nil, feature.NewInvalidParameterError("period must be greater than 0")
	}

	return &SimpleMovingAverage{
		period: period,
		values: make([]float64, 0, period),
		sum:    0.0,
	}, nil
}

// Next calculates the next SMA value from a float64 input.
func (sma *SimpleMovingAverage) Next(input float64) float64 {
	sma.values = append(sma.values, input)
	sma.sum += input

	if len(sma.values) > sma.period {
		// Remove the oldest value
		sma.sum -= sma.values[0]
		sma.values = sma.values[1:]
	}

	if len(sma.values) == 0 {
		return 0.0
	}

	return sma.sum / float64(len(sma.values))
}

// NextFromDataItem calculates the next SMA value from a DataItem (uses Close price).
func (sma *SimpleMovingAverage) NextFromDataItem(item feature.Close) float64 {
	return sma.Next(item.Close())
}

// NextFromKline calculates the next SMA value from a Kline (uses ClosePrice).
func (sma *SimpleMovingAverage) NextFromKline(kline *klineModel.Kline) float64 {
	return sma.Next(kline.ClosePrice)
}

// Period returns the period used by the indicator.
func (sma *SimpleMovingAverage) Period() int {
	return sma.period
}

// Reset resets the indicator to its initial state.
func (sma *SimpleMovingAverage) Reset() {
	sma.values = sma.values[:0]
	sma.sum = 0.0
}

// Value returns the current SMA value.
func (sma *SimpleMovingAverage) Value() float64 {
	if len(sma.values) == 0 {
		return 0.0
	}
	return sma.sum / float64(len(sma.values))
}
