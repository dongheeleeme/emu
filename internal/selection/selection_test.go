package selection

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseMultiSelection(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		maxVal int
		want   []int
	}{
		{"single number", "1", 5, []int{1}},
		{"single at max", "5", 5, []int{5}},
		{"space-separated", "1 3", 5, []int{1, 3}},
		{"extra whitespace", "  1   3   5  ", 5, []int{1, 3, 5}},
		{"range", "2..5", 5, []int{2, 3, 4, 5}},
		{"single-element range", "3..3", 5, []int{3}},
		{"mixed numbers and ranges", "1 3..5 7", 10, []int{1, 3, 4, 5, 7}},
		{"all keyword", "all", 3, []int{1, 2, 3}},
		{"ALL uppercase", "ALL", 4, []int{1, 2, 3, 4}},
		{"All with whitespace", "  All  ", 2, []int{1, 2}},
		{"dedup overlapping", "1 2 1..3", 5, []int{1, 2, 3}},
		{"sorted results", "5 1 3", 5, []int{1, 3, 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMultiSelection(tt.input, tt.maxVal)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseMultiSelectionErrors(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxVal   int
		contains string
	}{
		{"empty input", "", 5, "No selection made"},
		{"whitespace only", "   ", 5, "No selection made"},
		{"non-numeric", "abc", 5, "Invalid selection: 'abc'"},
		{"below 1", "0", 5, "out of bounds"},
		{"above max", "6", 5, "out of bounds"},
		{"invalid range", "a..b", 5, "Invalid range: 'a..b'"},
		{"range below 1", "0..3", 5, "out of bounds"},
		{"range above max", "3..6", 5, "out of bounds"},
		{"reversed range", "5..2", 5, "out of bounds"},
		{"negative number", "-1", 5, "out of bounds"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseMultiSelection(tt.input, tt.maxVal)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.contains) {
				t.Errorf("error %q should contain %q", err.Error(), tt.contains)
			}
		})
	}
}

func TestMultiSelectHint(t *testing.T) {
	hint := MultiSelectHint()
	if hint == "" {
		t.Error("expected non-empty hint")
	}
	if !strings.Contains(hint, "all") {
		t.Error("hint should mention 'all'")
	}
}
