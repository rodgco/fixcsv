# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**FixCSV** is a Go utility tool designed to fix CSV files exported from Excel. Excel's CSV export often lacks proper string handling, causing data integrity issues when loading files back into Excel or other applications.

### Problems the Tool Addresses
- Missing string quotes around fields
- Line breaks within cells (multiline fields)
- Decimal separator inconsistencies

## Technology Stack

- **Language:** Go 1.25.3
- **Module:** `github.com/rodgco/fixcsv`
- **Dependencies:** None (stdlib only)

## Project Status

This is an early-stage project with no implementation yet. Only scaffolding exists:
- `go.mod` - Go module definition
- `README.md` - Project documentation

## Development Commands

### Building
```bash
go build -o fixcsv
```

### Running Tests
```bash
go test ./...
```

### Running a Single Test
```bash
go test -run TestName ./...
```

### Linting
```bash
go fmt ./...
go vet ./...
```

### Running the Tool (once implemented)
```bash
./fixcsv <input.csv> <output.csv>
```

## Code Architecture (Once Implemented)

The project will likely need:

1. **Main Entry Point** - CLI handling for input/output file arguments
2. **CSV Parser** - Read and parse CSV files from Excel
3. **Validator** - Detect common CSV issues:
   - Missing quotes on string fields
   - Unquoted multiline cells
   - Decimal separator inconsistencies
4. **Fixer** - Apply corrections to detected issues
5. **Output Writer** - Write corrected CSV with proper formatting

### Suggested Package Structure
```
fixcsv/
├── main.go           (Entry point and CLI)
├── parser/           (CSV reading and parsing)
├── validator/        (Issue detection)
├── fixer/            (Issue correction)
└── *_test.go         (Unit tests)
```
