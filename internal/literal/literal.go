// Package literal reads and writes LeetCode's text format, which is JSON:
// [1,null,2], ["a","b"].
package literal

import (
	"encoding/json/v2"
	"fmt"
)

// Parse reads a list such as [1,null,2] into vals, which points to a slice.
func Parse(s string, vals any) error {
	if err := json.Unmarshal([]byte(s), vals); err != nil {
		return fmt.Errorf("parsing %q: %w", s, err)
	}

	return nil
}

// Format writes a list as LeetCode does, without spaces. It panics for
// values that JSON cannot hold, such as functions.
func Format(vals any) string {
	b, err := json.Marshal(vals)
	if err != nil {
		panic(fmt.Sprintf("formatting %v: %v", vals, err))
	}

	return string(b)
}
