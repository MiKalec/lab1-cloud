package weather

import (
	"math"
	"testing"
)

func TestConvertCelsiusToAll(t *testing.T) {
	tests := []struct {
		name      string
		celsius   float64
		wantF     float64
		wantK     float64
		tolerance float64
	}{
		{
			name:      "28.5 Celsius",
			celsius:   28.5,
			wantF:     83.3,
			wantK:     301.5, // 28.5 + 273
			tolerance: 0.01,
		},
		{
			name:      "0 Celsius",
			celsius:   0,
			wantF:     32,
			wantK:     273,
			tolerance: 0.01,
		},
		{
			name:      "100 Celsius",
			celsius:   100,
			wantF:     212,
			wantK:     373,
			tolerance: 0.01,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotF, gotK := ConvertCelsiusToAll(tt.celsius)
			if math.Abs(gotF-tt.wantF) > tt.tolerance {
				t.Errorf("ConvertCelsiusToAll() fahrenheit = %v, want %v", gotF, tt.wantF)
			}
			if math.Abs(gotK-tt.wantK) > tt.tolerance {
				t.Errorf("ConvertCelsiusToAll() kelvin = %v, want %v", gotK, tt.wantK)
			}
		})
	}
}
