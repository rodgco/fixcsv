package fixer

import (
	"strings"

	"github.com/rodgco/fixcsv/validator"
)

// FixRecords processes CSV records and fixes detected issues
func FixRecords(records [][]string) [][]string {
	fixedRecords := make([][]string, len(records))

	for i, record := range records {
		fixedRecords[i] = fixRecord(record)
	}

	return fixedRecords
}

// fixRecord processes a single CSV record and fixes issues
func fixRecord(record []string) []string {
	fixedRecord := make([]string, len(record))

	for j, field := range record {
		fixedRecord[j] = fixField(field, j)
	}

	return fixedRecord
}

// fixField applies corrections to a single field
func fixField(field string, columnIndex int) string {
	validatedField := validator.ValidateField(field, columnIndex)

	if len(validatedField.Issues) == 0 {
		return field
	}

	fixed := field

	// Fix each detected issue
	for _, issue := range validatedField.Issues {
		switch issue.Type {
		case "missing_quotes":
			fixed = ensureQuoted(fixed)
		case "unquoted_multiline":
			fixed = ensureQuoted(fixed)
		case "decimal_separator":
			// For now, we'll leave decimal separator issues as-is
			// They might be intentional based on locale
			_ = fixed
		}
	}

	return fixed
}

// ensureQuoted ensures a field is properly quoted
func ensureQuoted(field string) string {
	// If already quoted, return as-is
	if len(field) >= 2 && field[0] == '"' && field[len(field)-1] == '"' {
		return field
	}

	// Escape any existing quotes by doubling them
	escaped := strings.ReplaceAll(field, "\"", "\"\"")

	// Wrap in quotes
	return "\"" + escaped + "\""
}
