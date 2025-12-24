package indicators

import (
	"ofeisInfra/quant/market/kline/klineModel"

	"github.com/quant/feature-golang"
)

// RollingMax represents a rolling maximum (highest value) over a given window.
//
// It maintains a sliding window of values and returns the maximum value within that window.
// Unlike a simple maximum, it supports min_samples=1, meaning it returns the current maximum
// even when the window is not full.
//
// Parameters:
//   - period: size of the rolling window (must be > 0)
type RollingMax struct {
	period     int
	values     []float64
	maxValue   float64
	maxIndex   int
	curIndex   int
	minSamples int // minimum samples before returning valid result (default: 1)
}

// NewRollingMax creates a new RollingMax indicator.
// Returns an error if period is 0.
func NewRollingMax(period int) (*RollingMax, error) {
	return NewRollingMaxWithMinSamples(period, 1)
}

// NewRollingMaxWithMinSamples creates a new RollingMax indicator with a custom min_samples value.
// minSamples determines the minimum number of samples needed before returning a valid result.
// If minSamples is 1, it will return the current maximum even when the window is not full.
func NewRollingMaxWithMinSamples(period int, minSamples int) (*RollingMax, error) {
	if period <= 0 {
		return nil, feature.NewInvalidParameterError("period must be greater than 0")
	}
	if minSamples <= 0 {
		return nil, feature.NewInvalidParameterError("minSamples must be greater than 0")
	}
	if minSamples > period {
		return nil, feature.NewInvalidParameterError("minSamples must be <= period")
	}

	return &RollingMax{
		period:     period,
		values:     make([]float64, 0, period),
		maxValue:   -1e308, // negative infinity equivalent
		maxIndex:   -1,
		curIndex:   0,
		minSamples: minSamples,
	}, nil
}

// Next calculates the next rolling maximum from a float64 input.
func (rm *RollingMax) Next(input float64) float64 {
	// Add new value
	if len(rm.values) < rm.period {
		rm.values = append(rm.values, input)
	} else {
		// Replace oldest value
		oldIndex := rm.curIndex
		rm.values[oldIndex] = input
		rm.curIndex = (rm.curIndex + 1) % rm.period

		// If we replaced the old max, need to recalculate
		if rm.maxIndex == oldIndex {
			rm.recalculateMax()
		} else if input > rm.maxValue {
			// New value is greater than current max
			rm.maxValue = input
			rm.maxIndex = oldIndex
		}
		return rm.maxValue
	}

	// Update maximum for growing window
	if len(rm.values) == 1 {
		rm.maxValue = input
		rm.maxIndex = 0
	} else {
		// Check if new value is greater than current max
		if input > rm.maxValue {
			rm.maxValue = input
			rm.maxIndex = len(rm.values) - 1
		}
	}

	// Return max if we have enough samples
	if len(rm.values) >= rm.minSamples {
		return rm.maxValue
	}
	// If not enough samples, still return current max (min_samples=1 behavior)
	return rm.maxValue
}

// recalculateMax recalculates the maximum value and index from scratch.
func (rm *RollingMax) recalculateMax() {
	rm.maxValue = -1e308
	rm.maxIndex = -1
	for i, val := range rm.values {
		if val > rm.maxValue {
			rm.maxValue = val
			rm.maxIndex = i
		}
	}
}

// NextFromDataItem calculates the next rolling maximum from a DataItem (uses High price).
func (rm *RollingMax) NextFromDataItem(item feature.High) float64 {
	return rm.Next(item.High())
}

// NextFromKline calculates the next rolling maximum from a Kline (uses HighPrice).
func (rm *RollingMax) NextFromKline(kline *klineModel.Kline) float64 {
	return rm.Next(kline.HighPrice)
}

// Period returns the period used by the indicator.
func (rm *RollingMax) Period() int {
	return rm.period
}

// Reset resets the indicator to its initial state.
func (rm *RollingMax) Reset() {
	rm.values = rm.values[:0]
	rm.maxValue = -1e308
	rm.maxIndex = -1
	rm.curIndex = 0
}

// Value returns the current rolling maximum value.
func (rm *RollingMax) Value() float64 {
	if len(rm.values) == 0 {
		return 0.0
	}
	return rm.maxValue
}
