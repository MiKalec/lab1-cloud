package cep

import (
	"regexp"
	"strings"
)

var cepRegex = regexp.MustCompile(`^[0-9]{8}$`)

func Validate(cep string) bool {
	normalized := strings.ReplaceAll(cep, "-", "")
	normalized = strings.ReplaceAll(normalized, " ", "")
	return cepRegex.MatchString(normalized)
}

func Normalize(cep string) string {
	normalized := strings.ReplaceAll(cep, "-", "")
	normalized = strings.ReplaceAll(normalized, " ", "")
	return normalized
}
