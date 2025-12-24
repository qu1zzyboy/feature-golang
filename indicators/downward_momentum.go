package indicators

import (
	"ofeisInfra/quant/market/kline/klineModel"

	"github.com/quant/feature-golang"
)

// DownwardMomentum represents the downward momentum indicator.
//
// It calculates momentum as: drawdown_from_high × abs(price_change) when price is falling,
// otherwise returns 0.0.
//
// Formula:
//
//	downward_momentum = drawdown_from_high × abs(price_change_1m) if price_change_1m < 0
//	                  = 0.0 otherwise
//
// This indicator is composed of:
//   - DrawdownFromHigh: to calculate drawdown from rolling maximum
//   - PriceChange: to calculate price change rate (with shift=1)
//
// Parameters:
//   - trendWindow: size of the rolling window for maximum high (must be > 0)
//   - epsilon: small value to avoid division by zero (default: 1e-10)
type DownwardMomentum struct {
	trendWindow      int
	epsilon          float64
	drawdownFromHigh *DrawdownFromHigh
	priceChange      *PriceChange
	current          float64 // current momentum value
}

// NewDownwardMomentum creates a new DownwardMomentum indicator.
// trendWindow is the window size for calculating the rolling maximum high (e.g., 10 for 10 minutes).
// Returns an error if trendWindow is 0.
func NewDownwardMomentum(trendWindow int) (*DownwardMomentum, error) {
	return NewDownwardMomentumWithEpsilon(trendWindow, 1e-10)
}

// NewDownwardMomentumWithEpsilon creates a new DownwardMomentum indicator with custom epsilon.
func NewDownwardMomentumWithEpsilon(trendWindow int, epsilon float64) (*DownwardMomentum, error) {
	if trendWindow <= 0 {
		return nil, feature.NewInvalidParameterError("trendWindow must be greater than 0")
	}

	drawdownFromHigh, err := NewDrawdownFromHighWithEpsilon(trendWindow, epsilon)
	if err != nil {
		return nil, err
	}

	priceChange := NewPriceChangeWithShift(1)

	return &DownwardMomentum{
		trendWindow:      trendWindow,
		epsilon:          epsilon,
		drawdownFromHigh: drawdownFromHigh,
		priceChange:      priceChange,
		current:          0.0,
	}, nil
}

// Next calculates the downward momentum using High and Close prices.
func (dm *DownwardMomentum) Next(high, close float64) float64 {
	// Calculate drawdown from high
	drawdown := dm.drawdownFromHigh.Next(high, close)

	// Calculate price change (1 minute shift)
	priceChange := dm.priceChange.Next(close)

	// Calculate momentum: only when price is falling
	if priceChange < 0 {
		dm.current = drawdown * abs(priceChange)
		return dm.current
	}
	dm.current = 0.0
	return 0.0
}

// NextFromDataItem calculates the downward momentum from a DataItem.
func (dm *DownwardMomentum) NextFromDataItem(item feature.DataItemAccessor) float64 {
	return dm.Next(item.High(), item.Close())
}

// NextFromKline calculates the downward momentum from a Kline.
func (dm *DownwardMomentum) NextFromKline(kline *klineModel.Kline) float64 {
	return dm.Next(kline.HighPrice, kline.ClosePrice)
}

// NextReversed calculates the reversed downward momentum (negated value).
// This makes IC positive (larger value → positive future return).
func (dm *DownwardMomentum) NextReversed(high, close float64) float64 {
	return -dm.Next(high, close)
}

// NextReversedFromDataItem calculates the reversed downward momentum from a DataItem.
func (dm *DownwardMomentum) NextReversedFromDataItem(item feature.DataItemAccessor) float64 {
	return -dm.NextFromDataItem(item)
}

// NextReversedFromKline calculates the reversed downward momentum from a Kline.
func (dm *DownwardMomentum) NextReversedFromKline(kline *klineModel.Kline) float64 {
	return -dm.NextFromKline(kline)
}

// Period returns the trend window size used by the indicator.
func (dm *DownwardMomentum) Period() int {
	return dm.trendWindow
}

// Reset resets the indicator to its initial state.
func (dm *DownwardMomentum) Reset() {
	dm.drawdownFromHigh.Reset()
	dm.priceChange.Reset()
	dm.current = 0.0
}

// Value returns the current downward momentum value.
func (dm *DownwardMomentum) Value() float64 {
	return dm.current
}

// abs returns the absolute value of a float64.
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
