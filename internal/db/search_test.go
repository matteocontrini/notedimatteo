package db

import (
	"regexp"
	"testing"
)

func TestSearchPattern(t *testing.T) {
	tests := []struct {
		query, text string
		want        bool
	}{
		{"piu", "Di più", true},
		{"PIÙ", "di piu", true},
		{"citta", "CITTÀ", true},
		{"città", "citta\u0300", true},
		{"citta\u0300", "città", true},
		{"per che", "perché", false},
		{"più", "pi", false},
		{"Tiếng", "tieng", true},

		// Apostrophes
		{"dell'ai", "dell’AI", true},
		{"dell’ai", "dell'AI", true},
		{"dell", "dell'AI", true},

		// Regexp syntax
		{"c++", "C++", true},
		{"c++", "ccc", false},
		{"a.b", "axb", false},
		{`\d`, "1", false},
		{`\d`, `\d`, true},

		// Letters of other scripts match with their accents
		{"ά", "Ά", true},
		{"α", "ά", false},
		{"が", "が", true},
		{"한", "한", true},

		{"\x00", "a", false},
		{"\xff", "a", false},
	}

	for _, tt := range tests {
		re, err := regexp.Compile(searchPattern(tt.query))
		if err != nil {
			t.Errorf("%q: %v", tt.query, err)
			continue
		}
		if got := re.MatchString(tt.text); got != tt.want {
			t.Errorf("searching %q in %q = %t, want %t", tt.query, tt.text, got, tt.want)
		}
	}
}
