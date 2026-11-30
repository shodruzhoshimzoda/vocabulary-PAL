package domain_test

import (
	"errors"
	"strings"
	"testing"

	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

func TestNewWordInput(t *testing.T) {
	tests := []struct {
		name         string
		en, ru, info string
		wantFields   []string // empty = no error expected
	}{
		{"ok, spaces trimmed", "  apple ", "яблоко", "", nil},
		{"empty en", "   ", "яблоко", "", []string{"en"}},
		{"both fields empty", "", "", "", []string{"en", "ru"}},
		{"ru exceeds limit", "apple", strings.Repeat("я", domain.MaxWordLen+1), "", []string{"ru"}},
		{"ru at exact limit", "apple", strings.Repeat("я", domain.MaxWordLen), "", nil},
		{"info too long", "a", "б", strings.Repeat("x", domain.MaxInfoLen+1), []string{"info"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in, err := domain.NewWordInput(tt.en, tt.ru, tt.info, "")
			if len(tt.wantFields) == 0 {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if in.EN != strings.TrimSpace(tt.en) {
					t.Fatalf("en is not trimmed: %q", in.EN)
				}
				return
			}
			var valErr *domain.ValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("expected *ValidationError, got %v", err)
			}
			if len(valErr.Fields) != len(tt.wantFields) {
				t.Fatalf("field errors: %v, expected %v", valErr.Fields, tt.wantFields)
			}
			for _, f := range tt.wantFields {
				if valErr.Fields[f] == "" {
					t.Errorf("missing error for field %q", f)
				}
			}
		})
	}
}