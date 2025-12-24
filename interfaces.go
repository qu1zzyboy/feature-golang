package feature

// Next is the core interface for indicators that consume data items of type T and return Output.
// Typically T can be float64 or a struct similar to DataItem that implements
// interfaces necessary to calculate value of a particular indicator.
//
// In most cases Output is float64, but sometimes it can be different. For example for
// MACD it might be a struct since MACD returns multiple values.
type Next[T any] interface {
	Next(input T) any
}

// Reset resets an indicator to the initial state.
type Reset interface {
	Reset()
}

// Period returns the period used by the indicator.
type Period interface {
	Period() int
}

// Open represents the open price of a particular period.
type Open interface {
	Open() float64
}

// Close represents the close price of a particular period.
type Close interface {
	Close() float64
}

// Low represents the lowest price of a particular period.
type Low interface {
	Low() float64
}

// High represents the highest price of a particular period.
type High interface {
	High() float64
}

// Volume represents the trading volume of a particular trading period.
type Volume interface {
	Volume() float64
}

// Qav represents quote asset volume.
type Qav interface {
	Qav() *float64
}

// Tbbav represents taker buy base asset volume.
type Tbbav interface {
	Tbbav() *float64
}

// Tbqav represents taker buy quote asset volume.
type Tbqav interface {
	Tbqav() *float64
}

// Not represents number of trades.
type Not interface {
	Not() *uint64
}

// IsClosed indicates if a period is closed.
type IsClosed interface {
	IsClosed() *bool
}

// Timestamp represents a timestamp.
type Timestamp interface {
	Timestamp() uint64
}

// DataItemAccessor provides access to all OHLCV data
type DataItemAccessor interface {
	Open
	High
	Low
	Close
	Volume
}

// FullDataItemAccessor provides access to all data including optional fields
type FullDataItemAccessor interface {
	DataItemAccessor
	Qav
	Tbbav
	Tbqav
	Not
	Timestamp
}
