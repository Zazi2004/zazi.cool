package recipe

import (
	"errors"
	"strings"
	"testing"
)

func TestIngredientName(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{"kept as typed", "Oignon", "Oignon", false},
		{"spaces normalised", "  Lentilles   corail ", "Lentilles corail", false},
		{"accents kept", "Œufs", "Œufs", false},
		{"empty", "", "", true},
		{"only spaces", "   ", "", true},
		{"60 characters", strings.Repeat("é", 60), strings.Repeat("é", 60), false},
		{"61 characters", strings.Repeat("a", 61), "", true},
		{"60 after normalisation", " " + strings.Repeat("a", 60) + "  ", strings.Repeat("a", 60), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := IngredientName(tt.raw)
			var ve *ValidationError
			if tt.wantErr != errors.As(err, &ve) {
				t.Fatalf("IngredientName(%q) error = %v, want error %v", tt.raw, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("IngredientName(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}
