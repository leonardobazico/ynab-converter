package cobee_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ynabconverter/internal/ocr"
	"ynabconverter/pkg/reports"
	"ynabconverter/pkg/reports/cobee"
)

func TestScreenshotImporter(t *testing.T) {
	t.Parallel()

	t.Run("should ignore text read from icons in the left column", func(t *testing.T) {
		t.Parallel()
		// Arrange
		recognizer := ocr.CreateNull([]ocr.TextLine{
			{Text: "2 Dic 2026", Left: 0.05, Right: 0.19},
			{Text: "Tranvia Costa", Left: 0.18, Right: 0.45},
			{Text: "-19,60 €", Left: 0.78, Right: 0.94},
			{Text: "TRV", Left: 0.07, Right: 0.14},
			{Text: "De bolsa", Left: 0.19, Right: 0.33},
			{Text: "Ahorras 7,25 €", Left: 0.71, Right: 0.94},
			{Text: "YA", Left: 0.06, Right: 0.13},
			{Text: "Bar Mirador", Left: 0.18, Right: 0.38},
			{Text: "-9,00 €", Left: 0.79, Right: 0.94},
			{Text: "De bolsa", Left: 0.19, Right: 0.33},
		})
		importer := cobee.NewScreenshotImporter(recognizer)
		date := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
		// Act
		transactions, err := importer.ImportScreenshot(t.Context(), "screenshot.png", time.Time{})
		// Assert
		require.NoError(t, err)
		assert.Equal(t, []reports.Transaction{
			{Counterparty: "Tranvia Costa", Description: "De bolsa", Amount: -19.6, Datetime: date},
			{Counterparty: "Bar Mirador", Description: "De bolsa", Amount: -9, Datetime: date},
		}, transactions)
	})

	t.Run("should use the fallback date for transactions above the first date header", func(t *testing.T) {
		t.Parallel()
		// Arrange
		recognizer := ocr.CreateNull([]ocr.TextLine{
			{Text: "CAFE LUNA", Left: 0.14, Right: 0.29},
			{Text: "-€14.50", Left: 0.81, Right: 0.92},
			{Text: "Paid from delivery", Left: 0.14, Right: 0.31},
		})
		importer := cobee.NewScreenshotImporter(recognizer)
		fallbackDate := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
		// Act
		transactions, err := importer.ImportScreenshot(t.Context(), "screenshot.png", fallbackDate)
		// Assert
		require.NoError(t, err)
		assert.Equal(t, fallbackDate, transactions[0].Datetime)
	})

	t.Run("should fail when the screenshot cannot be read", func(t *testing.T) {
		t.Parallel()
		// Arrange
		importer := cobee.NewScreenshotImporter(ocr.NewTextRecognizer())
		// Act
		_, err := importer.ImportScreenshot(t.Context(), "does-not-exist.png", time.Time{})
		// Assert
		require.ErrorContains(t, err, "fail to open file")
	})
}
