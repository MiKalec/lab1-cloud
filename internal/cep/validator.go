package cep

import (
	"regexp"
	"strings"
)

var cepRegex = regexp.MustCompile(`^[0-9]{8}$`)

// Validate normalizes the CEP (removes hyphens and spaces) and checks if it has exactly 8 digits.
// Returns true if valid, false otherwise.
func Validate(cep string) bool {
	normalized := strings.ReplaceAll(cep, "-", "")
	normalized = strings.ReplaceAll(normalized, " ", "")
	return cepRegex.MatchString(normalized)
}

// Normalize returns the CEP with only digits (removes hyphens and spaces).
func Normalize(cep string) string {
	normalized := strings.ReplaceAll(cep, "-", "")
	normalized = strings.ReplaceAll(normalized, " ", "")
	return normalized
}
