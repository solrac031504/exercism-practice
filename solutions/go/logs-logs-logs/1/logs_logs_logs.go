package logs

import (
	"strings";
	"math";
	"unicode/utf8"
)

// Application identifies the application emitting the given log.
func Application(log string) string {
	recIndex := strings.IndexRune(log, '❗')
	searchIndex := strings.IndexRune(log, '🔍')
	weatherIndex := strings.IndexRune(log, '☀')
	indexes := []int{recIndex, searchIndex, weatherIndex}

	if recIndex == -1 && searchIndex == -1 && weatherIndex == -1 {
		return "default"
	}

	min := math.MaxInt32
	for _, value := range indexes {
		if value < min && value != -1 {
			min = value
		}
	}

	switch min {
	case recIndex:
		return "recommendation"
	case searchIndex:
		return "search"
	case weatherIndex:
		return "weather"
	default:
		return "default"
	}
}

// Replace replaces all occurrences of old with new, returning the modified log
// to the caller.
func Replace(log string, oldRune, newRune rune) string {
	return strings.ReplaceAll(log, string(oldRune), string(newRune))
}

// WithinLimit determines whether or not the number of characters in log is
// within the limit.
func WithinLimit(log string, limit int) bool {
	return utf8.RuneCountInString(log) <= limit
}
