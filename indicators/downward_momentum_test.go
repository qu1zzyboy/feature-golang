package indicators

import (
	"ofeisInfra/quant/market/kline/klineModel"
	"testing"
)

func TestDownwardMomentum_New(t *testing.T) {
	// Test invalid trend window
	_, err := NewDownwardMomentum(0)
	if err == nil {
		t.Error("Expected error for trend window 0")
	}

	// Test valid trend window
	dm, err := NewDownwardMomentum(10)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if dm == nil {
		t.Error("Expected non-nil DownwardMomentum")
	}
}

func TestDownwardMomentum_Next(t *testing.T) {
	dm, _ := NewDownwardMomentum(3)

	// First value: no change
	result1 := dm.Next(100.0, 100.0)
	if result1 != 0.0 {
		t.Errorf("Expected 0.0, got %.6f", result1)
	}

	// Price increases: high=110, close=108 (no downward momentum)
	result2 := dm.Next(110.0, 108.0)
	if result2 != 0.0 {
		t.Errorf("Expected 0.0 for price increase, got %.6f", result2)
	}

	// Price starts falling: high=110, close=105
	// drawdown = (110 - 105) / 110 ≈ 0.045455
	// price_change = (105 - 108) / 108 ≈ -0.027778 (negative)
	// momentum = 0.045455 * 0.027778 ≈ 0.001263
	result3 := dm.Next(110.0, 105.0)
	if result3 <= 0.0 {
		t.Errorf("Expected positive momentum, got %.6f", result3)
	}

	// Verify calculation
	expectedDrawdown := (110.0 - 105.0) / 110.0
	expectedPriceChange := (105.0 - 108.0) / 108.0
	expectedMomentum := expectedDrawdown * abs(expectedPriceChange) // abs because price_change is negative
	if abs(result3-expectedMomentum) > 1e-6 {
		t.Errorf("Expected momentum %.6f, got %.6f", expectedMomentum, result3)
	}
}

func TestDownwardMomentum_NextFromKline(t *testing.T) {
	dm, _ := NewDownwardMomentum(3)

	kline1 := &klineModel.Kline{
		HighPrice:  100.0,
		ClosePrice: 100.0,
	}
	result1 := dm.NextFromKline(kline1)
	if result1 != 0.0 {
		t.Errorf("Expected 0.0, got %.6f", result1)
	}

	kline2 := &klineModel.Kline{
		HighPrice:  110.0,
		ClosePrice: 108.0,
	}
	result2 := dm.NextFromKline(kline2)
	if result2 != 0.0 {
		t.Errorf("Expected 0.0 for price increase, got %.6f", result2)
	}

	kline3 := &klineModel.Kline{
		HighPrice:  110.0,
		ClosePrice: 105.0,
	}
	result3 := dm.NextFromKline(kline3)
	if result3 <= 0.0 {
		t.Errorf("Expected positive momentum, got %.6f", result3)
	}
}

func TestDownwardMomentum_NextReversed(t *testing.T) {
	dm, _ := NewDownwardMomentum(3)

	// Setup
	dm.Next(100.0, 100.0)
	dm.Next(110.0, 108.0)

	// Calculate momentum and reversed
	momentum := dm.Next(110.0, 105.0)
	reversed := dm.NextReversed(110.0, 105.0)

	// Reversed should be negative of momentum
	if reversed != -momentum {
		t.Errorf("Expected reversed to be -momentum, got momentum=%.6f, reversed=%.6f", momentum, reversed)
	}
}

func TestDownwardMomentum_NextReversedFromKline(t *testing.T) {
	dm1, _ := NewDownwardMomentum(3)
	dm2, _ := NewDownwardMomentum(3)

	// Setup both indicators with same data
	kline1 := &klineModel.Kline{HighPrice: 100.0, ClosePrice: 100.0}
	kline2 := &klineModel.Kline{HighPrice: 110.0, ClosePrice: 108.0}
	dm1.NextFromKline(kline1)
	dm2.NextFromKline(kline1)
	dm1.NextFromKline(kline2)
	dm2.NextFromKline(kline2)

	// Calculate momentum and reversed momentum
	kline3 := &klineModel.Kline{HighPrice: 110.0, ClosePrice: 105.0}
	momentum := dm1.NextFromKline(kline3)
	reversed := dm2.NextReversedFromKline(kline3)

	// Reversed should be negative of momentum
	if reversed != -momentum {
		t.Errorf("Expected reversed to be -momentum, got momentum=%.6f, reversed=%.6f", momentum, reversed)
	}
}

func TestDownwardMomentum_Reset(t *testing.T) {
	dm, _ := NewDownwardMomentum(3)

	dm.Next(100.0, 100.0)
	dm.Next(110.0, 108.0)

	dm.Reset()

	// After reset, first value should have no momentum
	result := dm.Next(100.0, 100.0)
	if result != 0.0 {
		t.Errorf("Expected 0.0 after reset, got %.6f", result)
	}
}

func TestDownwardMomentum_Period(t *testing.T) {
	dm, _ := NewDownwardMomentum(10)
	if dm.Period() != 10 {
		t.Errorf("Expected period 10, got %d", dm.Period())
	}
}

func TestDownwardMomentum_Value(t *testing.T) {
	dm, _ := NewDownwardMomentum(3)

	dm.Next(100.0, 100.0)
	value := dm.Value()
	if value != 0.0 {
		t.Errorf("Expected value 0.0, got %.6f", value)
	}

	dm.Next(110.0, 108.0)
	dm.Next(110.0, 105.0)
	value = dm.Value()
	if value <= 0.0 {
		t.Errorf("Expected positive value, got %.6f", value)
	}
}

func TestDownwardMomentum_OnlyFallingPrice(t *testing.T) {
	dm, _ := NewDownwardMomentum(3)

	// Setup
	dm.Next(100.0, 100.0)
	dm.Next(110.0, 108.0)

	// Price continues to rise: should have no momentum
	result := dm.Next(112.0, 110.0)
	if result != 0.0 {
		t.Errorf("Expected 0.0 for rising price, got %.6f", result)
	}

	// Price falls: should have momentum
	result = dm.Next(112.0, 108.0)
	if result <= 0.0 {
		t.Errorf("Expected positive momentum for falling price, got %.6f", result)
	}
}

func TestDownwardMomentum_CalculationLogic(t *testing.T) {
	// Test case matching Python logic
	dm, _ := NewDownwardMomentum(3)

	// Step 1: high=100, close=100
	// high_10m = 100, drawdown = 0, price_change = 0 (first value)
	result1 := dm.Next(100.0, 100.0)
	if result1 != 0.0 {
		t.Errorf("Step 1: Expected 0.0, got %.6f", result1)
	}

	// Step 2: high=110, close=108
	// high_10m = 110, drawdown = (110-108)/110 ≈ 0.01818
	// price_change = (108-100)/100 = 0.08 (positive, so momentum = 0)
	result2 := dm.Next(110.0, 108.0)
	if result2 != 0.0 {
		t.Errorf("Step 2: Expected 0.0 (price rising), got %.6f", result2)
	}

	// Step 3: high=110, close=105
	// high_10m = 110, drawdown = (110-105)/110 ≈ 0.04545
	// price_change = (105-108)/108 ≈ -0.02778 (negative)
	// momentum = 0.04545 * 0.02778 ≈ 0.00126
	result3 := dm.Next(110.0, 105.0)
	expectedDrawdown := (110.0 - 105.0) / 110.0
	expectedPriceChange := (105.0 - 108.0) / 108.0
	expectedMomentum := expectedDrawdown * expectedPriceChange
	if result3 != expectedMomentum {
		t.Errorf("Step 3: Expected momentum %.6f, got %.6f", expectedMomentum, result3)
	}
}

