package exportutil

import (
	"strings"
	"time"
)

const timeLayout = "2006-01-02 15:04:05"

// FormatTime formats a time value for common spreadsheet exports.
func FormatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format(timeLayout)
}

// FormatTimePtr formats nullable time values.
func FormatTimePtr(value *time.Time) string {
	if value == nil {
		return ""
	}
	return FormatTime(*value)
}

// BoolText formats booleans as Chinese yes/no text.
func BoolText(value bool) string {
	if value {
		return "是"
	}
	return "否"
}

// MapLabel maps a code value to a display label. Unknown values are preserved.
func MapLabel(value string, labels map[string]string) string {
	value = strings.TrimSpace(value)
	if label, ok := labels[value]; ok {
		return label
	}
	return value
}
