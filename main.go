package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/rodgco/fixcsv/parser"
	"github.com/rodgco/fixcsv/fixer"
)

func main() {
	flag.Parse()
	args := flag.Args()

	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: fixcsv <input.csv> <output.csv>\n")
		os.Exit(1)
	}

	inputFile := args[0]
	outputFile := args[1]

	// Parse the CSV file
	records, err := parser.ParseCSV(inputFile)
	if err != nil {
		log.Fatalf("Error parsing CSV: %v", err)
	}

	// Fix issues in the records
	fixedRecords := fixer.FixRecords(records)

	// Write the corrected CSV
	err = parser.WriteCSV(outputFile, fixedRecords)
	if err != nil {
		log.Fatalf("Error writing CSV: %v", err)
	}

	fmt.Printf("Successfully fixed CSV file. Output written to %s\n", outputFile)
}
