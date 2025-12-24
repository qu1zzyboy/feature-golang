package indicators

import (
	"ofeisInfra/quant/market/kline/klineModel"

	"github.com/quant/feature-golang"
)

// ExponentialMovingAverage represents an exponential moving average (EMA), also known as
// an exponentially weighted moving average (EWMA).
//
// It is a type of infinite impulse response filter that applies weighting factors which
// decrease exponentially. The weighting for each older datum decreases exponentially, never reaching zero.
//
// Formula:
//
//	EMA_t = α * p_t + (1 - α) * EMA_{t-1}
//	where α = 2 / (period + 1)
//
// Parameters:
//   - period: number of periods (must be > 0)
type ExponentialMovingAverage struct {
	period  int
	k       float64
	current float64
	isNew   bool
}

// NewExponentialMovingAverage creates a new ExponentialMovingAverage indicator.
// Returns an error if period is 0.
func NewExponentialMovingAverage(period int) (*ExponentialMovingAverage, error) {
	if period <= 0 {
		return nil, feature.NewInvalidParameterError("period must be greater than 0")
	}

	return &ExponentialMovingAverage{
		period:  period,
		k:       2.0 / float64(period+1),
		current: 0.0,
		isNew:   true,
	}, nil
}

// Next calculates the next EMA value from a float64 input.
func (ema *ExponentialMovingAverage) Next(input float64) float64 {
	if ema.isNew {
		ema.isNew = false
		ema.current = input
	} else {
		ema.current = ema.k*input + (1.0-ema.k)*ema.current
	}
	return ema.current
}

// NextFromDataItem calculates the next EMA value from a DataItem (uses Close price).
func (ema *ExponentialMovingAverage) NextFromDataItem(item feature.Close) float64 {
	return ema.Next(item.Close())
}

// NextFromKline calculates the next EMA value from a Kline (uses ClosePrice).
func (ema *ExponentialMovingAverage) NextFromKline(kline *klineModel.Kline) float64 {
	return ema.Next(kline.ClosePrice)
}

// Period returns the period used by the indicator.
func (ema *ExponentialMovingAverage) Period() int {
	return ema.period
}

// Reset resets the indicator to its initial state.
func (ema *ExponentialMovingAverage) Reset() {
	ema.current = 0.0
	ema.isNew = true
}

// Value returns the current EMA value.
func (ema *ExponentialMovingAverage) Value() float64 {
	return ema.current
}
