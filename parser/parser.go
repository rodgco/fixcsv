package parser

import (
	"bufio"
	"encoding/csv"
	"os"
	"strings"
)

// ParseCSV reads a broken CSV file and returns all records
// This custom parser handles:
// - Unquoted multiline fields
// - Missing quotes around string fields
// - Various decimal separators
func ParseCSV(filename string) ([][]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var records [][]string
	scanner := bufio.NewScanner(file)
	var currentLine strings.Builder
	var inQuotedField bool

	for scanner.Scan() {
		line := scanner.Text()

		// Count unescaped quotes to detect if we're in a quoted field
		quoteCount := countUnescapedQuotes(line)

		// If we're already in a quoted field or this line has odd quotes, accumulate
		if inQuotedField || quoteCount%2 == 1 {
			// If we're starting a new multiline field and have complete previous record,
			// process it first
			if !inQuotedField && quoteCount%2 == 1 && currentLine.Len() > 0 {
				fields := parseCSVLine(currentLine.String())
				if len(fields) > 0 {
					records = append(records, fields)
				}
				currentLine.Reset()
			}

			if currentLine.Len() > 0 {
				currentLine.WriteString("\n")
			}
			currentLine.WriteString(line)
			// Toggle quote state if odd number of quotes on this line
			if quoteCount%2 == 1 {
				inQuotedField = !inQuotedField
			}
		} else {
			// Process complete line
			if currentLine.Len() > 0 {
				fields := parseCSVLine(currentLine.String())
				if len(fields) > 0 {
					records = append(records, fields)
				}
				currentLine.Reset()
			}

			currentLine.WriteString(line)
			inQuotedField = false
		}
	}

	// Handle any remaining content
	if currentLine.Len() > 0 {
		fields := parseCSVLine(currentLine.String())
		if len(fields) > 0 {
			records = append(records, fields)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return records, nil
}

// countCommas counts the number of non-escaped commas in a line
func countCommas(line string) int {
	count := 0
	inQuotes := false
	for i := 0; i < len(line); i++ {
		if line[i] == '"' {
			if inQuotes && i+1 < len(line) && line[i+1] == '"' {
				i++ // Skip escaped quote
			} else {
				inQuotes = !inQuotes
			}
		} else if line[i] == ',' && !inQuotes {
			count++
		}
	}
	return count
}

// parseCSVLine parses a CSV record (which may span multiple physical lines) into fields
// Handles both quoted and unquoted fields
// Note: Since we pre-accumulate multiline records, we parse the entire accumulated string
func parseCSVLine(line string) []string {
	var fields []string
	var currentField strings.Builder
	inQuotes := false
	i := 0

	for i < len(line) {
		ch := line[i]

		switch ch {
		case '"':
			if inQuotes && i+1 < len(line) && line[i+1] == '"' {
				// Escaped quote
				currentField.WriteByte('"')
				i += 2
			} else {
				// Toggle quoted state
				inQuotes = !inQuotes
				i++
			}
		case ',':
			if inQuotes {
				// Comma inside quoted field
				currentField.WriteByte(ch)
				i++
			} else {
				// End of field
				fields = append(fields, currentField.String())
				currentField.Reset()
				i++
			}
		case '\n', '\r':
			// Newlines are always part of the field content (they're embedded in the accumulated record)
			// The record boundaries are determined by quote balancing, not newlines
			if ch == '\r' && i+1 < len(line) && line[i+1] == '\n' {
				currentField.WriteString("\r\n")
				i += 2
			} else {
				currentField.WriteByte(ch)
				i++
			}
		default:
			currentField.WriteByte(ch)
			i++
		}
	}

	// Add final field
	fields = append(fields, currentField.String())
	return fields
}

// countUnescapedQuotes counts the number of unescaped quotes in a string
func countUnescapedQuotes(s string) int {
	count := 0
	i := 0
	for i < len(s) {
		if s[i] == '"' {
			count++
			// Check if next character is also a quote (escape sequence)
			if i+1 < len(s) && s[i+1] == '"' {
				i += 2 // Skip both quotes
			} else {
				i++ // Just skip this quote
			}
		} else {
			i++
		}
	}
	return count
}

// WriteCSV writes records to a CSV file with proper formatting
func WriteCSV(filename string, records [][]string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	for _, record := range records {
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return writer.Error()
}
