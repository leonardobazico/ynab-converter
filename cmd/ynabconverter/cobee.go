package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"ynabconverter/internal/ocr"
	"ynabconverter/pkg/reports"
	"ynabconverter/pkg/reports/cobee"
)

func cobeeScreenshot(cobeeCmd *flag.FlagSet, screenshotFile, fallbackDateText *string) {
	if cobeeCmd.Parse(os.Args[2:]) != nil {
		os.Exit(1)
	}

	if *screenshotFile == "" {
		fmt.Fprintf(os.Stderr, "it is required to set a file to be converted\n\n")
		cobeeCmd.Usage()
		os.Exit(1)
	}

	fallbackDate, err := parseFallbackDate(*fallbackDateText)
	if err != nil {
		log.Fatal(err)
	}

	importer := cobee.NewScreenshotImporter(ocr.NewTextRecognizer())
	transactions, err := importer.ImportScreenshot(context.Background(), *screenshotFile, fallbackDate)
	if err != nil {
		log.Fatalf("Error importing screenshot: %v (pass -date when the screenshot shows no date header)", err)
	}

	transactioners := make([]reports.Transactioner, 0, len(transactions))
	for _, transaction := range transactions {
		transactioners = append(transactioners, transaction)
	}

	writeYnabCsv(transactioners)
}

func parseFallbackDate(fallbackDateText string) (time.Time, error) {
	if fallbackDateText == "" {
		return time.Time{}, nil
	}

	fallbackDate, err := time.Parse(time.DateOnly, fallbackDateText)
	if err != nil {
		return time.Time{}, fmt.Errorf("-date must look like 2026-12-31: %w", err)
	}

	return fallbackDate, nil
}
