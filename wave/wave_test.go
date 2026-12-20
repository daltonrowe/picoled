package wave

import (
	"math"
	"testing"
)

func TestSampleRange(t *testing.T) {
	for i := 0; i < 1000; i++ {
		w := Sample(float64(i)*0.173, 7.3)
		if w < 0 || w > 1 {
			t.Fatalf("Sample out of range: %v", w)
		}
	}
}

func TestSamplePeriod(t *testing.T) {
	if d := math.Abs(Sample(0, 4) - 0.5); d > 1e-9 {
		t.Errorf("phase 0 = %v, want 0.5", Sample(0, 4))
	}
	if d := math.Abs(Sample(1, 4) - 1); d > 1e-9 {
		t.Errorf("quarter period = %v, want 1", Sample(1, 4))
	}
	if d := math.Abs(Sample(3, 4) - 0); d > 1e-9 {
		t.Errorf("three quarters = %v, want 0", Sample(3, 4))
	}
}
