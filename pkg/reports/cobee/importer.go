package cobee

import (
	"context"
	"fmt"
	"time"

	"ynabconverter/internal/ocr"
	"ynabconverter/pkg/reports"
)

// Cobee draws merchant logos in a left column that OCR reads as text ("TMB", "Metro", "YA"); measured on real
// screenshots that text ends before 0.16 of the width, while merchant names and date headers reach past 0.18.
const iconColumnRightEdge = 0.18

type ScreenshotImporter struct {
	recognizer ocr.TextRecognizer
}

func NewScreenshotImporter(recognizer ocr.TextRecognizer) ScreenshotImporter {
	return ScreenshotImporter{recognizer: recognizer}
}

// ImportScreenshot reads the transactions of a Cobee screenshot. See ParseLines for fallbackDate.
func (importer ScreenshotImporter) ImportScreenshot(
	ctx context.Context,
	screenshotPath string,
	fallbackDate time.Time,
) ([]reports.Transaction, error) {
	textLines, err := importer.recognizer.RecognizeLines(ctx, screenshotPath)
	if err != nil {
		return nil, fmt.Errorf("fail to read screenshot: %w", err)
	}

	return ParseLines(withoutIconText(textLines), fallbackDate)
}

func withoutIconText(textLines []ocr.TextLine) []string {
	lines := make([]string, 0, len(textLines))
	for _, textLine := range textLines {
		isIconText := textLine.Right < iconColumnRightEdge && !dateHeaderPattern.MatchString(textLine.Text)
		if !isIconText {
			lines = append(lines, textLine.Text)
		}
	}

	return lines
}
