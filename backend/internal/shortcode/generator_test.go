package shortcode

import (
	"strings"
	"testing"
)

func TestRandomGenerator_Generate(t *testing.T) {
	generator := RandomGenerator{}

	tests := []struct {
		name    string
		length  int
		wantErr bool
	}{
		{"negative length", -1, true},
		{"zero length", 0, true},
		{"length of 1", 1, false},
		{"length of 8", 8, false},
		{"max length", 32, false},
		{"length of 33", 33, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := generator.Generate(tt.length)

			if tt.wantErr && err == nil {
				t.Errorf("Invalid length %d provided, expected error", tt.length)
			}

			if !tt.wantErr {
				if err != nil {
					t.Fatalf("Unexpected error for valid length %d", tt.length)
				}

				if len(code) != tt.length {
					t.Errorf("Expected length: %d, Actual length: %d", tt.length, len(code))
				}

				for _, char := range code {
					if !strings.ContainsRune(alphabet, char) {
						t.Errorf("invalid character: %q", char)
					}
				}
			}
		})
	}
}
