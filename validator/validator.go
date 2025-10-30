package validator

import (
	"strings"
	"unicode"
)

// Issue represents a CSV formatting issue
type Issue struct {
	Field   int    // Column index
	Type    string // Type of issue (missing_quotes, unquoted_multiline, decimal_separator)
	Message string
}

// Field represents a CSV field with detected issues
type Field struct {
	Value  string
	Issues []Issue
}

// ValidateField checks a field for common CSV issues
func ValidateField(field string, columnIndex int) Field {
	f := Field{
		Value:  field,
		Issues: []Issue{},
	}

	// Check for unquoted strings with special characters
	if needsQuoting(field) && !isQuoted(field) {
		f.Issues = append(f.Issues, Issue{
			Field:   columnIndex,
			Type:    "missing_quotes",
			Message: "Field contains special characters but is not quoted",
		})
	}

	// Check for multiline cells
	if strings.Contains(field, "\n") && !isQuoted(field) {
		f.Issues = append(f.Issues, Issue{
			Field:   columnIndex,
			Type:    "unquoted_multiline",
			Message: "Field contains line breaks but is not quoted",
		})
	}

	// Check for common decimal separator issues (comma vs dot)
	if hasDecimalSeparatorIssue(field) {
		f.Issues = append(f.Issues, Issue{
			Field:   columnIndex,
			Type:    "decimal_separator",
			Message: "Field may have inconsistent decimal separator",
		})
	}

	return f
}

// needsQuoting checks if a field should be quoted
func needsQuoting(field string) bool {
	return strings.Contains(field, ",") ||
		strings.Contains(field, "\"") ||
		strings.Contains(field, "\n") ||
		strings.ContainsAny(field, "\r")
}

// isQuoted checks if a field is properly quoted
func isQuoted(field string) bool {
	return len(field) >= 2 && field[0] == '"' && field[len(field)-1] == '"'
}

// hasDecimalSeparatorIssue checks for potential decimal separator inconsistencies
func hasDecimalSeparatorIssue(field string) bool {
	// Simple heuristic: if it looks like a number with comma as decimal separator
	// (European format) but no thousands separator, it might be an issue when
	// imported to systems expecting dot separator
	if !strings.Contains(field, ",") {
		return false
	}

	// Check if it looks like a decimal number (digit, comma, digits)
	parts := strings.Split(field, ",")
	if len(parts) == 2 {
		// Check if both parts are numeric-like
		if isNumericLike(parts[0]) && isNumericLike(parts[1]) {
			return true
		}
	}

	return false
}

// isNumericLike checks if a string looks like a number (possibly with whitespace)
func isNumericLike(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) == 0 {
		return false
	}

	for _, r := range s {
		if !unicode.IsDigit(r) && r != '-' && r != '+' && r != ' ' {
			return false
		}
	}

	return true
}
