package indicators

import (
	"ofeisInfra/quant/market/kline/klineModel"

	"github.com/quant/feature-golang"
)

// PriceChange represents the price change rate over a given period.
//
// It calculates the percentage change from the previous value (shift=1) or from N periods ago.
// Formula: (current - previous) / (previous + epsilon)
//
// Parameters:
//   - shift: number of periods to look back (default: 1)
//   - epsilon: small value to avoid division by zero (default: 1e-10)
type PriceChange struct {
	shift     int
	epsilon   float64
	history   []float64
	prevValue float64
	isNew     bool
}

// NewPriceChange creates a new PriceChange indicator with shift=1.
func NewPriceChange() *PriceChange {
	return NewPriceChangeWithShift(1)
}

// NewPriceChangeWithShift creates a new PriceChange indicator with a custom shift value.
func NewPriceChangeWithShift(shift int) *PriceChange {
	if shift <= 0 {
		shift = 1
	}
	return &PriceChange{
		shift:     shift,
		epsilon:   1e-10,
		history:   make([]float64, 0, shift+1),
		prevValue: 0.0,
		isNew:     true,
	}
}

// NewPriceChangeWithEpsilon creates a new PriceChange indicator with custom shift and epsilon.
func NewPriceChangeWithEpsilon(shift int, epsilon float64) *PriceChange {
	pc := NewPriceChangeWithShift(shift)
	pc.epsilon = epsilon
	return pc
}

// Next calculates the price change rate from a float64 input.
func (pc *PriceChange) Next(input float64) float64 {
	if pc.isNew {
		pc.isNew = false
		pc.prevValue = input
		pc.history = append(pc.history, input)
		return 0.0 // No change on first value
	}

	// Add to history
	pc.history = append(pc.history, input)

	// Keep only the last (shift+1) values
	if len(pc.history) > pc.shift+1 {
		pc.history = pc.history[len(pc.history)-(pc.shift+1):]
	}

	// Calculate change if we have enough history
	if len(pc.history) > pc.shift {
		prevValue := pc.history[len(pc.history)-pc.shift-1]
		change := (input - prevValue) / (prevValue + pc.epsilon)
		pc.prevValue = input
		return change
	}

	pc.prevValue = input
	return 0.0
}

// NextFromDataItem calculates the price change rate from a DataItem (uses Close price).
func (pc *PriceChange) NextFromDataItem(item feature.Close) float64 {
	return pc.Next(item.Close())
}

// NextFromKline calculates the price change rate from a Kline (uses ClosePrice).
func (pc *PriceChange) NextFromKline(kline *klineModel.Kline) float64 {
	return pc.Next(kline.ClosePrice)
}

// Reset resets the indicator to its initial state.
func (pc *PriceChange) Reset() {
	pc.history = pc.history[:0]
	pc.prevValue = 0.0
	pc.isNew = true
}

// Value returns the last calculated price change rate.
func (pc *PriceChange) Value() float64 {
	if len(pc.history) < 2 {
		return 0.0
	}
	current := pc.history[len(pc.history)-1]
	if len(pc.history) > pc.shift {
		prev := pc.history[len(pc.history)-pc.shift-1]
		return (current - prev) / (prev + pc.epsilon)
	}
	return 0.0
}
