package indicators

import (
	"ofeisInfra/quant/market/kline/klineModel"
	"testing"
)

func TestRollingMax_New(t *testing.T) {
	// Test invalid period
	_, err := NewRollingMax(0)
	if err == nil {
		t.Error("Expected error for period 0")
	}

	// Test valid period
	rm, err := NewRollingMax(3)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if rm == nil {
		t.Error("Expected non-nil RollingMax")
	}
}

func TestRollingMax_Next(t *testing.T) {
	rm, _ := NewRollingMax(3)

	// First value
	result1 := rm.Next(4.0)
	if result1 != 4.0 {
		t.Errorf("Expected 4.0, got %.2f", result1)
	}

	// Second value: max(4.0, 1.2) = 4.0
	result2 := rm.Next(1.2)
	if result2 != 4.0 {
		t.Errorf("Expected 4.0, got %.2f", result2)
	}

	// Third value: max(4.0, 1.2, 5.0) = 5.0
	result3 := rm.Next(5.0)
	if result3 != 5.0 {
		t.Errorf("Expected 5.0, got %.2f", result3)
	}

	// Fourth value: max(1.2, 5.0, 3.0) = 5.0
	result4 := rm.Next(3.0)
	if result4 != 5.0 {
		t.Errorf("Expected 5.0, got %.2f", result4)
	}

	// Fifth value: max(5.0, 3.0, 4.0) = 5.0
	result5 := rm.Next(4.0)
	if result5 != 5.0 {
		t.Errorf("Expected 5.0, got %.2f", result5)
	}

	// Sixth value: max(3.0, 4.0, 0.0) = 4.0
	result6 := rm.Next(0.0)
	if result6 != 4.0 {
		t.Errorf("Expected 4.0, got %.2f", result6)
	}
}

func TestRollingMax_NextFromKline(t *testing.T) {
	rm, _ := NewRollingMax(3)

	kline1 := &klineModel.Kline{HighPrice: 100.0}
	result1 := rm.NextFromKline(kline1)
	if result1 != 100.0 {
		t.Errorf("Expected 100.0, got %.2f", result1)
	}

	kline2 := &klineModel.Kline{HighPrice: 105.0}
	result2 := rm.NextFromKline(kline2)
	if result2 != 105.0 {
		t.Errorf("Expected 105.0, got %.2f", result2)
	}

	kline3 := &klineModel.Kline{HighPrice: 98.0}
	result3 := rm.NextFromKline(kline3)
	if result3 != 105.0 {
		t.Errorf("Expected 105.0, got %.2f", result3)
	}

	kline4 := &klineModel.Kline{HighPrice: 110.0}
	result4 := rm.NextFromKline(kline4)
	if result4 != 110.0 {
		t.Errorf("Expected 110.0, got %.2f", result4)
	}
}

func TestRollingMax_Reset(t *testing.T) {
	rm, _ := NewRollingMax(3)

	rm.Next(4.0)
	rm.Next(10.0)
	rm.Next(4.0)

	rm.Reset()

	// After reset, first value should be the input itself
	result := rm.Next(8.0)
	if result != 8.0 {
		t.Errorf("Expected 8.0 after reset, got %.2f", result)
	}
}

func TestRollingMax_Period(t *testing.T) {
	rm, _ := NewRollingMax(5)
	if rm.Period() != 5 {
		t.Errorf("Expected period 5, got %d", rm.Period())
	}
}

func TestRollingMax_Value(t *testing.T) {
	rm, _ := NewRollingMax(3)

	rm.Next(4.0)
	value := rm.Value()
	if value != 4.0 {
		t.Errorf("Expected value 4.0, got %.2f", value)
	}

	rm.Next(10.0)
	value = rm.Value()
	if value != 10.0 {
		t.Errorf("Expected value 10.0, got %.2f", value)
	}
}

func TestRollingMax_WithMinSamples(t *testing.T) {
	rm, err := NewRollingMaxWithMinSamples(3, 1)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	// With min_samples=1, should return value even with only one sample
	result := rm.Next(5.0)
	if result != 5.0 {
		t.Errorf("Expected 5.0, got %.2f", result)
	}
}
