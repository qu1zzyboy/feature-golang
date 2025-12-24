package feature

import (
	"time"
)

// DataItem is used as an input for indicators.
// It contains OHLCV (Open, High, Low, Close, Volume) data and optional fields.
type DataItem struct {
	open      float64
	high      float64
	low       float64
	close     float64
	volume    float64
	qav       *float64 // Quote asset volume
	tbbav     *float64 // Taker buy base asset volume
	tbqav     *float64 // Taker buy quote asset volume
	not       *uint64  // Number of trades
	timestamp *uint64  // Unix timestamp
}

// NewDataItem creates a new DataItem with required fields.
func NewDataItem(open, high, low, close, volume float64) (*DataItem, error) {
	item := &DataItem{
		open:   open,
		high:   high,
		low:    low,
		close:  close,
		volume: volume,
	}
	if err := item.validate(); err != nil {
		return nil, err
	}
	return item, nil
}

// validate checks if the DataItem has valid values
func (d *DataItem) validate() error {
	// Check OHLCV constraints
	if d.low > d.open || d.low > d.close || d.low > d.high {
		return NewDataItemInvalidError("low must be <= open, close, and high")
	}
	if d.high < d.open || d.high < d.close {
		return NewDataItemInvalidError("high must be >= open and close")
	}
	if d.volume < 0 {
		return NewDataItemInvalidError("volume must be >= 0")
	}

	// Validate optional fields
	if d.qav != nil && *d.qav < 0 {
		return NewDataItemInvalidError("qav must be >= 0")
	}
	if d.tbbav != nil && *d.tbbav < 0 {
		return NewDataItemInvalidError("tbbav must be >= 0")
	}
	if d.tbqav != nil && *d.tbqav < 0 {
		return NewDataItemInvalidError("tbqav must be >= 0")
	}

	return nil
}

// Builder returns a new DataItemBuilder
func Builder() *DataItemBuilder {
	return &DataItemBuilder{}
}

// DataItemBuilder is used to build DataItem instances
type DataItemBuilder struct {
	open      *float64
	high      *float64
	low       *float64
	close     *float64
	volume    *float64
	qav       *float64
	tbbav     *float64
	tbqav     *float64
	not       *uint64
	timestamp *uint64
}

// Open sets the open price
func (b *DataItemBuilder) Open(val float64) *DataItemBuilder {
	b.open = &val
	return b
}

// High sets the high price
func (b *DataItemBuilder) High(val float64) *DataItemBuilder {
	b.high = &val
	return b
}

// Low sets the low price
func (b *DataItemBuilder) Low(val float64) *DataItemBuilder {
	b.low = &val
	return b
}

// Close sets the close price
func (b *DataItemBuilder) Close(val float64) *DataItemBuilder {
	b.close = &val
	return b
}

// Volume sets the volume
func (b *DataItemBuilder) Volume(val float64) *DataItemBuilder {
	b.volume = &val
	return b
}

// Qav sets the quote asset volume
func (b *DataItemBuilder) Qav(val float64) *DataItemBuilder {
	b.qav = &val
	return b
}

// Tbbav sets the taker buy base asset volume
func (b *DataItemBuilder) Tbbav(val float64) *DataItemBuilder {
	b.tbbav = &val
	return b
}

// Tbqav sets the taker buy quote asset volume
func (b *DataItemBuilder) Tbqav(val float64) *DataItemBuilder {
	b.tbqav = &val
	return b
}

// Not sets the number of trades
func (b *DataItemBuilder) Not(val uint64) *DataItemBuilder {
	b.not = &val
	return b
}

// Timestamp sets the timestamp
func (b *DataItemBuilder) Timestamp(val uint64) *DataItemBuilder {
	b.timestamp = &val
	return b
}

// TimestampNow sets the timestamp to the current time
func (b *DataItemBuilder) TimestampNow() *DataItemBuilder {
	now := uint64(time.Now().Unix())
	b.timestamp = &now
	return b
}

// Build creates a DataItem from the builder
func (b *DataItemBuilder) Build() (*DataItem, error) {
	if b.open == nil || b.high == nil || b.low == nil || b.close == nil || b.volume == nil {
		return nil, NewDataItemIncompleteError("missing required fields")
	}

	item := &DataItem{
		open:      *b.open,
		high:      *b.high,
		low:       *b.low,
		close:     *b.close,
		volume:    *b.volume,
		qav:       b.qav,
		tbbav:     b.tbbav,
		tbqav:     b.tbqav,
		not:       b.not,
		timestamp: b.timestamp,
	}

	if err := item.validate(); err != nil {
		return nil, err
	}

	return item, nil
}

// Implement interfaces

// Open returns the open price
func (d *DataItem) Open() float64 {
	return d.open
}

// High returns the high price
func (d *DataItem) High() float64 {
	return d.high
}

// Low returns the low price
func (d *DataItem) Low() float64 {
	return d.low
}

// Close returns the close price
func (d *DataItem) Close() float64 {
	return d.close
}

// Volume returns the volume
func (d *DataItem) Volume() float64 {
	return d.volume
}

// Qav returns the quote asset volume
func (d *DataItem) Qav() *float64 {
	return d.qav
}

// Tbbav returns the taker buy base asset volume
func (d *DataItem) Tbbav() *float64 {
	return d.tbbav
}

// Tbqav returns the taker buy quote asset volume
func (d *DataItem) Tbqav() *float64 {
	return d.tbqav
}

// Not returns the number of trades
func (d *DataItem) Not() *uint64 {
	return d.not
}

// Timestamp returns the timestamp
func (d *DataItem) Timestamp() uint64 {
	if d.timestamp == nil {
		return 0
	}
	return *d.timestamp
}

// HasTimestamp checks if the DataItem has a timestamp
func (d *DataItem) HasTimestamp() bool {
	return d.timestamp != nil
}

