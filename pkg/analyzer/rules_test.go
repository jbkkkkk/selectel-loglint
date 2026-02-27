package analyzer

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzerIntegration(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, New(), "slog_cases", "zap_cases")
}

func TestSensitiveKeywords(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     "contains_password",
			input:    "user password: ",
			expected: true,
		},
		{
			name:     "contains_token",
			input:    "auth token=",
			expected: true,
		},
		{
			name:     "contains_apikey",
			input:    "API key is",
			expected: true,
		},
		{
			name:     "no_sensitive_data",
			input:    "server started",
			expected: false,
		},
		{
			name:     "case_insensitive",
			input:    "PASSWORD",
			expected: true,
		},
		{
			name:     "partial_match",
			input:    "setPassword",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, found := containsSensitiveKeyword(tt.input)
			if found != tt.expected {
				t.Errorf("containsSensitiveKeyword(%q) = %v, want %v", tt.input, found, tt.expected)
			}
		})
	}
}

func TestIsEmoji(t *testing.T) {
	tests := []struct {
		name     string
		r        rune
		expected bool
	}{
		{
			name:     "rocket_emoji",
			r:        '🚀',
			expected: true,
		},
		{
			name:     "regular_letter",
			r:        'a',
			expected: false,
		},
		{
			name:     "regular_punctuation",
			r:        '!',
			expected: false,
		},
		{
			name:     "smiley_face",
			r:        '😀',
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isEmoji(tt.r)
			if result != tt.expected {
				t.Errorf("isEmoji(%q) = %v, want %v", tt.r, result, tt.expected)
			}
		})
	}
}

func TestIsPunct(t *testing.T) {
	tests := []struct {
		name     string
		r        rune
		expected bool
	}{
		{
			name:     "exclamation_mark",
			r:        '!',
			expected: true,
		},
		{
			name:     "period",
			r:        '.',
			expected: true,
		},
		{
			name:     "comma",
			r:        ',',
			expected: true,
		},
		{
			name:     "letter_a",
			r:        'a',
			expected: false,
		},
		{
			name:     "digit_1",
			r:        '1',
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isPunct(tt.r)
			if result != tt.expected {
				t.Errorf("isPunct(%q) = %v, want %v", tt.r, result, tt.expected)
			}
		})
	}
}