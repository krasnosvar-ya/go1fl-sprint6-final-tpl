package main

import (
	"testing"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func TestService(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		hasError bool
	}{
		{
			name:     "Test Morse to Text",
			input:    ".--. .-. .. .-- . -\n",
			expected: "ПРИВЕТ",
			hasError: false,
		},
		{
			name:     "Test Text to Morse",
			input:    "Привет\n",
			expected: ".--. .-. .. .-- . -",
			hasError: false,
		},
		{
			name:     "Test Empty Input",
			input:    "",
			expected: "",
			hasError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.Convert(tt.input)
			if (err != nil) != tt.hasError {
				t.Fatalf("Convert() error = %v, hasError %v", err, tt.hasError)
			}
			if !tt.hasError && result != tt.expected {
				t.Fatalf("Convert() = %v, want %v", result, tt.expected)
			}
		})
	}
}
