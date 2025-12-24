package indicators

import (
	"ofeisInfra/quant/market/kline/klineModel"
	"testing"
)

func TestSimpleMovingAverage_New(t *testing.T) {
	// Test invalid period
	_, err := NewSimpleMovingAverage(0)
	if err == nil {
		t.Error("Expected error for period 0")
	}

	// Test valid period
	sma, err := NewSimpleMovingAverage(3)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if sma == nil {
		t.Error("Expected non-nil SMA")
	}
}

func TestSimpleMovingAverage_Next(t *testing.T) {
	sma, _ := NewSimpleMovingAverage(3)

	// First value
	result1 := sma.Next(2.0)
	if result1 != 2.0 {
		t.Errorf("Expected 2.0, got %.2f", result1)
	}

	// Second value: (2.0 + 5.0) / 2 = 3.5
	result2 := sma.Next(5.0)
	expected2 := 3.5
	if result2 != expected2 {
		t.Errorf("Expected %.2f, got %.2f", expected2, result2)
	}

	// Third value: (2.0 + 5.0 + 1.0) / 3 = 2.67
	result3 := sma.Next(1.0)
	expected3 := 2.6666666666666665
	if result3 != expected3 {
		t.Errorf("Expected %.2f, got %.2f", expected3, result3)
	}

	// Fourth value: (5.0 + 1.0 + 6.25) / 3 = 4.08
	result4 := sma.Next(6.25)
	expected4 := 4.083333333333333
	if result4 != expected4 {
		t.Errorf("Expected %.2f, got %.2f", expected4, result4)
	}
}

func TestSimpleMovingAverage_NextFromKline(t *testing.T) {
	sma, _ := NewSimpleMovingAverage(3)

	kline1 := &klineModel.Kline{ClosePrice: 100.0}
	result1 := sma.NextFromKline(kline1)
	if result1 != 100.0 {
		t.Errorf("Expected 100.0, got %.2f", result1)
	}

	kline2 := &klineModel.Kline{ClosePrice: 105.0}
	result2 := sma.NextFromKline(kline2)
	expected2 := 102.5 // (100 + 105) / 2
	if result2 != expected2 {
		t.Errorf("Expected %.2f, got %.2f", expected2, result2)
	}

	kline3 := &klineModel.Kline{ClosePrice: 98.0}
	result3 := sma.NextFromKline(kline3)
	expected3 := 101.0 // (100 + 105 + 98) / 3
	if result3 != expected3 {
		t.Errorf("Expected %.2f, got %.2f", expected3, result3)
	}
}

func TestSimpleMovingAverage_Reset(t *testing.T) {
	sma, _ := NewSimpleMovingAverage(3)

	sma.Next(2.0)
	sma.Next(5.0)
	sma.Next(1.0)

	sma.Reset()

	// After reset, first value should be the input itself
	result := sma.Next(10.0)
	if result != 10.0 {
		t.Errorf("Expected 10.0 after reset, got %.2f", result)
	}
}

func TestSimpleMovingAverage_Period(t *testing.T) {
	sma, _ := NewSimpleMovingAverage(5)
	if sma.Period() != 5 {
		t.Errorf("Expected period 5, got %d", sma.Period())
	}
}

func TestSimpleMovingAverage_Value(t *testing.T) {
	sma, _ := NewSimpleMovingAverage(3)

	sma.Next(2.0)
	value := sma.Value()
	if value != 2.0 {
		t.Errorf("Expected value 2.0, got %.2f", value)
	}

	sma.Next(5.0)
	value = sma.Value()
	expected := 3.5
	if value != expected {
		t.Errorf("Expected value %.2f, got %.2f", expected, value)
	}
}
