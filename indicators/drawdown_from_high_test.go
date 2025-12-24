package indicators

import (
	"ofeisInfra/quant/market/kline/klineModel"
	"testing"
)

func TestDrawdownFromHigh_New(t *testing.T) {
	// Test invalid window size
	_, err := NewDrawdownFromHigh(0)
	if err == nil {
		t.Error("Expected error for window size 0")
	}

	// Test valid window size
	dd, err := NewDrawdownFromHigh(10)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if dd == nil {
		t.Error("Expected non-nil DrawdownFromHigh")
	}
}

func TestDrawdownFromHigh_Next(t *testing.T) {
	dd, _ := NewDrawdownFromHigh(3)

	// First value: high=100, close=100, no drawdown yet
	result1 := dd.Next(100.0, 100.0)
	if result1 != 0.0 {
		t.Errorf("Expected 0.0, got %.6f", result1)
	}

	// High increases to 110, close=108
	// drawdown = (110 - 108) / 110 ≈ 0.018182
	result2 := dd.Next(110.0, 108.0)
	expected2 := (110.0 - 108.0) / 110.0
	if abs(result2-expected2) > 1e-10 {
		t.Errorf("Expected %.6f, got %.6f", expected2, result2)
	}

	// High stays at 110, close drops to 105
	// drawdown = (110 - 105) / 110 ≈ 0.045455
	result3 := dd.Next(110.0, 105.0)
	expected3 := (110.0 - 105.0) / 110.0
	if abs(result3-expected3) > 1e-10 {
		t.Errorf("Expected %.6f, got %.6f", expected3, result3)
	}
}

func TestDrawdownFromHigh_NextFromKline(t *testing.T) {
	dd, _ := NewDrawdownFromHigh(3)

	kline1 := &klineModel.Kline{
		HighPrice:  100.0,
		ClosePrice: 100.0,
	}
	result1 := dd.NextFromKline(kline1)
	if result1 != 0.0 {
		t.Errorf("Expected 0.0, got %.6f", result1)
	}

	kline2 := &klineModel.Kline{
		HighPrice:  110.0,
		ClosePrice: 108.0,
	}
	result2 := dd.NextFromKline(kline2)
	expected2 := (110.0 - 108.0) / 110.0
	if abs(result2-expected2) > 1e-10 {
		t.Errorf("Expected %.6f, got %.6f", expected2, result2)
	}

	kline3 := &klineModel.Kline{
		HighPrice:  110.0,
		ClosePrice: 105.0,
	}
	result3 := dd.NextFromKline(kline3)
	expected3 := (110.0 - 105.0) / 110.0
	if abs(result3-expected3) > 1e-10 {
		t.Errorf("Expected %.6f, got %.6f", expected3, result3)
	}
}

func TestDrawdownFromHigh_Reset(t *testing.T) {
	dd, _ := NewDrawdownFromHigh(3)

	dd.Next(100.0, 100.0)
	dd.Next(110.0, 108.0)

	dd.Reset()

	// After reset, first value should have no drawdown
	result := dd.Next(100.0, 100.0)
	if result != 0.0 {
		t.Errorf("Expected 0.0 after reset, got %.6f", result)
	}
}

func TestDrawdownFromHigh_Period(t *testing.T) {
	dd, _ := NewDrawdownFromHigh(10)
	if dd.Period() != 10 {
		t.Errorf("Expected period 10, got %d", dd.Period())
	}
}

func TestDrawdownFromHigh_Value(t *testing.T) {
	dd, _ := NewDrawdownFromHigh(3)

	dd.Next(100.0, 100.0)
	value := dd.Value()
	if value != 0.0 {
		t.Errorf("Expected value 0.0, got %.6f", value)
	}

	dd.Next(110.0, 108.0)
	value = dd.Value()
	expected := (110.0 - 108.0) / 110.0
	if abs(value-expected) > 1e-10 {
		t.Errorf("Expected value %.6f, got %.6f", expected, value)
	}
}

func TestDrawdownFromHigh_RollingWindow(t *testing.T) {
	dd, _ := NewDrawdownFromHigh(3)

	// Build up window
	dd.Next(100.0, 100.0) // max_high = 100
	dd.Next(110.0, 108.0) // max_high = 110
	dd.Next(105.0, 103.0) // max_high = 110

	// Now window is full, next value should use max from window
	result := dd.Next(108.0, 105.0)
	// max_high should still be 110 (from window), drawdown = (110 - 105) / 110
	expected := (110.0 - 105.0) / 110.0
	if abs(result-expected) > 1e-10 {
		t.Errorf("Expected %.6f, got %.6f", expected, result)
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
