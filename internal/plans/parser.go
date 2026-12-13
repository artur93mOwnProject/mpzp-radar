package plans

import (
	"fmt"
	"time"
)

// dateLayouts lists the date formats used by the poznan.pl API.
var dateLayouts = []string{
	time.DateOnly,           // 2022-11-08
	"2006-01-02 15:04:05.0", // 2022-11-22 00:00:00.0
}

// parseDate parses s using the first matching layout.
func parseDate(s string) (time.Time, error) {
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported date format: %q", s)
}
