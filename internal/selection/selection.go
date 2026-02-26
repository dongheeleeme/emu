package selection

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// ParseMultiSelection parses fish-style multi-selection input.
//
// Supports:
//
//	"1"         → [1]
//	"1 3"       → [1, 3]
//	"2..5"      → [2, 3, 4, 5]
//	"1 3..5 7"  → [1, 3, 4, 5, 7]
//	"all"       → [1, 2, ..., maxVal]
//
// Returns sorted unique list of 1-based indices.
func ParseMultiSelection(input string, maxVal int) ([]int, error) {
	trimmed := strings.ToLower(strings.TrimSpace(input))

	if trimmed == "all" {
		result := make([]int, maxVal)
		for i := range result {
			result[i] = i + 1
		}
		return result, nil
	}

	indices := make(map[int]bool)
	tokens := strings.Fields(trimmed)

	if len(tokens) == 0 {
		return nil, fmt.Errorf("No selection made")
	}

	for _, token := range tokens {
		if strings.Contains(token, "..") {
			parts := strings.SplitN(token, "..", 2)
			start, err1 := strconv.Atoi(parts[0])
			end, err2 := strconv.Atoi(parts[1])
			if err1 != nil || err2 != nil {
				return nil, fmt.Errorf("Invalid range: '%s'", token)
			}
			if start < 1 || end > maxVal || start > end {
				return nil, fmt.Errorf("Range %d..%d out of bounds (1-%d)", start, end, maxVal)
			}
			for i := start; i <= end; i++ {
				indices[i] = true
			}
		} else {
			val, err := strconv.Atoi(token)
			if err != nil {
				return nil, fmt.Errorf("Invalid selection: '%s'", token)
			}
			if val < 1 || val > maxVal {
				return nil, fmt.Errorf("Selection %d out of bounds (1-%d)", val, maxVal)
			}
			indices[val] = true
		}
	}

	result := make([]int, 0, len(indices))
	for k := range indices {
		result = append(result, k)
	}
	sort.Ints(result)
	return result, nil
}

func MultiSelectHint() string {
	return "Enter IDs or ranges separated by spaces (e.g. '1', '1 3', '2..4', 'all')"
}
