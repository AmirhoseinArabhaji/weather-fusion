package units

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestConversions(t *testing.T) {
	if got := Temp(0, Metric); got != 0 {
		t.Errorf("metric temp changed: %v", got)
	}
	if got := Temp(100, Imperial); !almostEqual(got, 212) {
		t.Errorf("expected 212°F, got %v", got)
	}
	if got := TempDelta(10, Imperial); !almostEqual(got, 18) {
		t.Errorf("expected 18°F delta, got %v", got)
	}
	if got := Wind(10, Imperial); !almostEqual(got, 22.36936) {
		t.Errorf("expected 22.36936 mph, got %v", got)
	}
	if got := Distance(10, Imperial); !almostEqual(got, 6.21371) {
		t.Errorf("expected 6.21371 mi, got %v", got)
	}
	if Normalize("") != Metric || Normalize("metric") != Metric || Normalize("imperial") != Imperial {
		t.Errorf("unexpected Normalize results")
	}
}
