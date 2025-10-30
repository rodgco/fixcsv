package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseCSVBasic(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected [][]string
	}{
		{
			name:    "Simple CSV",
			content: "a,b,c\n1,2,3\n",
			expected: [][]string{
				{"a", "b", "c"},
				{"1", "2", "3"},
			},
		},
		{
			name:    "CSV with quoted fields",
			content: `"name","age"
"John",25
`,
			expected: [][]string{
				{"name", "age"},
				{"John", "25"},
			},
		},
		{
			name:    "Quoted field with comma",
			content: `name,address
John,"123 Main St, Apt 4"
`,
			expected: [][]string{
				{"name", "address"},
				{"John", "123 Main St, Apt 4"},
			},
		},
		{
			name:    "Quoted field with escaped quotes",
			content: `name,quote
John,"He said ""hello"""
`,
			expected: [][]string{
				{"name", "quote"},
				{"John", `He said "hello"`},
			},
		},
		{
			name:    "Multiline quoted field",
			content: "name,description\nJohn,\"This is a\nmultiline\ndescription\"\n",
			expected: [][]string{
				{"name", "description"},
				{"John", "This is a\nmultiline\ndescription"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temporary file
			tmpFile, err := os.CreateTemp("", "test*.csv")
			if err != nil {
				t.Fatalf("Failed to create temp file: %v", err)
			}
			defer os.Remove(tmpFile.Name())

			if _, err := tmpFile.WriteString(tt.content); err != nil {
				t.Fatalf("Failed to write temp file: %v", err)
			}
			tmpFile.Close()

			// Parse the file
			records, err := ParseCSV(tmpFile.Name())
			if err != nil {
				t.Fatalf("ParseCSV failed: %v", err)
			}

			// Check results
			if len(records) != len(tt.expected) {
				t.Errorf("Expected %d records, got %d", len(tt.expected), len(records))
			}

			for i, expectedRecord := range tt.expected {
				if i >= len(records) {
					break
				}
				if len(records[i]) != len(expectedRecord) {
					t.Errorf("Record %d: expected %d fields, got %d", i, len(expectedRecord), len(records[i]))
				}

				for j, expectedField := range expectedRecord {
					if j >= len(records[i]) {
						break
					}
					if records[i][j] != expectedField {
						t.Errorf("Record %d, field %d: expected %q, got %q", i, j, expectedField, records[i][j])
					}
				}
			}
		})
	}
}

func TestCountUnescapedQuotes(t *testing.T) {
	tests := []struct {
		input    string
		expected int
		comment  string
	}{
		{`hello`, 0, "No quotes"},
		{`"hello"`, 2, "Two unescaped quotes"},
		{`"hello"world"`, 3, "Three unescaped quotes"},
		{`he""llo`, 1, "Double quote counts as 1 unescaped quote (escape pair)"},
		{`"he""llo"`, 3, "Opening quote + escape pair + closing quote"},
		{`"""`, 2, "Three quotes: opening + escape pair"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := countUnescapedQuotes(tt.input)
			if result != tt.expected {
				t.Errorf("countUnescapedQuotes(%q) = %d, expected %d (%s)", tt.input, result, tt.expected, tt.comment)
			}
		})
	}
}

func TestParseCSVLine(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{
			input:    `a,b,c`,
			expected: []string{"a", "b", "c"},
		},
		{
			input:    `"a","b","c"`,
			expected: []string{"a", "b", "c"},
		},
		{
			input:    `a,"b,c",d`,
			expected: []string{"a", "b,c", "d"},
		},
		{
			input:    `"a""b",c`,
			expected: []string{`a"b`, "c"},
		},
		{
			input:    `a,"b
c",d`,
			expected: []string{"a", "b\nc", "d"},
		},
		{
			input:    ``,
			expected: []string{""},
		},
		{
			input:    `a,,c`,
			expected: []string{"a", "", "c"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := parseCSVLine(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("parseCSVLine(%q) returned %d fields, expected %d", tt.input, len(result), len(tt.expected))
			}

			for i, expectedField := range tt.expected {
				if i >= len(result) {
					break
				}
				if result[i] != expectedField {
					t.Errorf("Field %d: expected %q, got %q", i, expectedField, result[i])
				}
			}
		})
	}
}

func TestWriteCSV(t *testing.T) {
	records := [][]string{
		{"name", "age"},
		{"John", "25"},
		{"Jane", "30"},
	}

	// Create temporary file
	tmpFile, err := os.CreateTemp("", "write*.csv")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	// Write CSV
	if err := WriteCSV(tmpFile.Name(), records); err != nil {
		t.Fatalf("WriteCSV failed: %v", err)
	}

	// Read back and verify
	content, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to read written file: %v", err)
	}

	// Check that file contains expected data
	contentStr := string(content)
	if len(contentStr) == 0 {
		t.Error("Written file is empty")
	}

	// Parse the written file to verify it's valid CSV
	readRecords, err := ParseCSV(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to parse written file: %v", err)
	}

	if len(readRecords) != len(records) {
		t.Errorf("Expected %d records, got %d", len(records), len(readRecords))
	}
}

func TestExcelBrokenCSV(t *testing.T) {
	// Simulate a broken Excel CSV with multiline fields
	content := `Name,Value,Description
John,100,This is a
multiline description
for John
Jane,200,"This is a properly
quoted multiline description"
Bob,300,No description
`

	tmpFile, err := os.CreateTemp("", "broken*.csv")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}
	tmpFile.Close()

	records, err := ParseCSV(tmpFile.Name())
	if err != nil {
		t.Fatalf("ParseCSV failed: %v", err)
	}

	// Should handle the broken formatting
	if len(records) == 0 {
		t.Error("Expected to parse some records")
	}

	// Write it back out (should be properly formatted)
	outputFile := filepath.Join(os.TempDir(), "fixed.csv")
	defer os.Remove(outputFile)

	if err := WriteCSV(outputFile, records); err != nil {
		t.Fatalf("WriteCSV failed: %v", err)
	}

	// Verify output is valid CSV
	rereadRecords, err := ParseCSV(outputFile)
	if err != nil {
		t.Fatalf("Failed to reread fixed CSV: %v", err)
	}

	if len(rereadRecords) != len(records) {
		t.Errorf("Records changed after write/read: %d -> %d", len(records), len(rereadRecords))
	}
}
