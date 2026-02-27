package cep

import "testing"

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		cep  string
		want bool
	}{
		{"8 digits", "01310100", true},
		{"with hyphen", "01310-100", true},
		{"with spaces", "01310 100", true},
		{"7 digits", "0131010", false},
		{"9 digits", "013101001", false},
		{"letters", "01310A00", false},
		{"empty", "", false},
		{"alphanumeric", "95010A10", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Validate(tt.cep); got != tt.want {
				t.Errorf("Validate(%q) = %v, want %v", tt.cep, got, tt.want)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		name string
		cep  string
		want string
	}{
		{"plain", "01310100", "01310100"},
		{"with hyphen", "01310-100", "01310100"},
		{"with spaces", "01310 100", "01310100"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Normalize(tt.cep); got != tt.want {
				t.Errorf("Normalize(%q) = %v, want %v", tt.cep, got, tt.want)
			}
		})
	}
}
