package taon

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Columns allows to parse comma separated list of columns
type Columns []string

// Set is a setter for Columns
func (c *Columns) Set(value string) error {
	parts := strings.Split(value, ",")
	*c = append(*c, parts...)
	return nil
}

func (c *Columns) String() string {
	if c == nil {
		return "[]"
	}
	return fmt.Sprintf("[%s]", strings.Join(*c, " "))
}

// resolve expands nested selectors against flattened keys. Without selectors,
// preserve the default of taking the headers from the first record.
func (c Columns) resolve(records ...map[string]string) []string {
	if len(c) == 0 {
		if len(records) == 0 {
			return nil
		}
		return slices.Sorted(maps.Keys(records[0]))
	}

	names := make(map[string]bool)
	for _, record := range records {
		for key := range record {
			names[key] = true
		}
	}
	keys := slices.Sorted(maps.Keys(names))
	var result []string
	seen := make(map[string]bool)
	add := func(key string) {
		if !seen[key] {
			result = append(result, key)
			seen[key] = true
		}
	}
	for _, selector := range c {
		if names[selector] {
			add(selector)
			continue
		}
		matched := false
		for _, key := range keys {
			if matchesColumn(selector, key) {
				add(key)
				matched = true
			}
		}
		if !matched {
			// Keep a blank column for a missing field, as for exact names.
			add(selector)
		}
	}
	return result
}

func matchesColumn(selector, key string) bool {
	switch {
	case strings.HasSuffix(selector, ".*"):
		return strings.HasPrefix(key, strings.TrimSuffix(selector, "*"))
	case strings.HasPrefix(selector, "*."):
		return strings.HasSuffix(key, strings.TrimPrefix(selector, "*"))
	case !strings.Contains(selector, "."):
		return strings.HasSuffix(key, "."+selector)
	default:
		return false
	}
}
