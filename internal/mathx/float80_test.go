package mathx

import (
	"math"
	"testing"
)

func TestFloat80Float64OutOfRange(t *testing.T) {
	testCases := []struct {
		name     string
		se       uint16
		m        uint64
		expected float64
	}{
		{"one", 0x3FFF, 1 << 63, 1},
		{"max double", 0x43FE, 0xFFFFFFFFFFFFF800, math.MaxFloat64},
		{"too large", 0x444B, 0xC1F27CC6F3875D04, math.Inf(1)},
		{"too large negative", 0xC426, 0xA8B621587CB3AD0B, math.Inf(-1)},
		{"largest exponent below inf", 0x7FFE, 1 << 63, math.Inf(1)},
		{"too small", 0x0AD6, 0xD5104DC76695721D, 0},
		{"too small negative", 0x8AD6, 0xD5104DC76695721D, math.Copysign(0, -1)},
		{"denormal binary80 exponent", 0x0000, 0x8000000000000000, 0},
		{"binary64 smallest subnormal", 0x3BCD, 1 << 63, math.SmallestNonzeroFloat64},
		{"infinity", 0x7FFF, 1 << 63, math.Inf(1)},
		{"negative infinity", 0xFFFF, 1 << 63, math.Inf(-1)},
	}
	for _, tC := range testCases {
		t.Run(tC.name, func(t *testing.T) {
			actual := NewFloat80FromBits(tC.se, tC.m).Float64()
			if math.Float64bits(actual) != math.Float64bits(tC.expected) {
				t.Errorf("expected %v, got %v", tC.expected, actual)
			}
		})
	}

	// NaN with only low fraction bits set must stay NaN, not become infinity
	if f := NewFloat80FromBits(0x7FFF, 1<<63|1).Float64(); !math.IsNaN(f) {
		t.Errorf("expected NaN, got %v", f)
	}
}
