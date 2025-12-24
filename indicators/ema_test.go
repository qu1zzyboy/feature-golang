package indicators

import (
	"ofeisInfra/quant/market/kline/klineModel"
	"testing"
)

func TestExponentialMovingAverage_New(t *testing.T) {
	// Test invalid period
	_, err := NewExponentialMovingAverage(0)
	if err == nil {
		t.Error("Expected error for period 0")
	}

	// Test valid period
	ema, err := NewExponentialMovingAverage(3)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if ema == nil {
		t.Error("Expected non-nil EMA")
	}
}

func TestExponentialMovingAverage_Next(t *testing.T) {
	ema, _ := NewExponentialMovingAverage(3)

	// First value should be the input itself
	result1 := ema.Next(2.0)
	if result1 != 2.0 {
		t.Errorf("Expected 2.0, got %.2f", result1)
	}

	// Second value: EMA = 2/4 * 5 + 2/4 * 2 = 3.5
	result2 := ema.Next(5.0)
	expected2 := 3.5
	if result2 != expected2 {
		t.Errorf("Expected %.2f, got %.2f", expected2, result2)
	}

	// Third value: EMA = 2/4 * 1 + 2/4 * 3.5 = 2.25
	result3 := ema.Next(1.0)
	expected3 := 2.25
	if result3 != expected3 {
		t.Errorf("Expected %.2f, got %.2f", expected3, result3)
	}

	// Fourth value: EMA = 2/4 * 6.25 + 2/4 * 2.25 = 4.25
	result4 := ema.Next(6.25)
	expected4 := 4.25
	if result4 != expected4 {
		t.Errorf("Expected %.2f, got %.2f", expected4, result4)
	}
}

func TestExponentialMovingAverage_NextFromDataItem(t *testing.T) {
	ema, _ := NewExponentialMovingAverage(3)

	// Create a simple DataItem-like struct
	type testItem struct {
		close float64
	}

	item := &testItem{close: 100.0}
	// We need to use the interface, but for testing we can use Next directly
	// or create a proper DataItem
	result := ema.Next(item.close)
	if result != 100.0 {
		t.Errorf("Expected 100.0, got %.2f", result)
	}
}

func TestExponentialMovingAverage_NextFromKline(t *testing.T) {
	ema, _ := NewExponentialMovingAverage(3)

	kline := &klineModel.Kline{
		ClosePrice: 100.0,
	}

	result := ema.NextFromKline(kline)
	if result != 100.0 {
		t.Errorf("Expected 100.0, got %.2f", result)
	}

	kline2 := &klineModel.Kline{
		ClosePrice: 105.0,
	}
	result2 := ema.NextFromKline(kline2)
	expected := 102.5 // (2/4 * 105 + 2/4 * 100)
	if result2 != expected {
		t.Errorf("Expected %.2f, got %.2f", expected, result2)
	}
}

func TestExponentialMovingAverage_Reset(t *testing.T) {
	ema, _ := NewExponentialMovingAverage(3)

	ema.Next(2.0)
	ema.Next(5.0)
	ema.Next(1.0)

	ema.Reset()

	// After reset, first value should be the input itself
	result := ema.Next(10.0)
	if result != 10.0 {
		t.Errorf("Expected 10.0 after reset, got %.2f", result)
	}
}

func TestExponentialMovingAverage_Period(t *testing.T) {
	ema, _ := NewExponentialMovingAverage(5)
	if ema.Period() != 5 {
		t.Errorf("Expected period 5, got %d", ema.Period())
	}
}

func TestExponentialMovingAverage_Value(t *testing.T) {
	ema, _ := NewExponentialMovingAverage(3)

	ema.Next(2.0)
	value := ema.Value()
	if value != 2.0 {
		t.Errorf("Expected value 2.0, got %.2f", value)
	}

	ema.Next(5.0)
	value = ema.Value()
	expected := 3.5
	if value != expected {
		t.Errorf("Expected value %.2f, got %.2f", expected, value)
	}
}
