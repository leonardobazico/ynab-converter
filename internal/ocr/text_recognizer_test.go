package ocr_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ynabconverter/internal/ocr"
)

func TestTextRecognizer(t *testing.T) {
	t.Parallel()

	t.Run("should read the text lines of a screenshot in reading order", func(t *testing.T) {
		t.Parallel()

		if os.Getenv("SKIP_INTEGRATION") == "true" {
			t.Skip("Skipping integration test")
		}
		// Given
		recognizer := ocr.NewTextRecognizer()
		screenshotPath := cobeeExamplePath("spanish_several_days.png")
		// When
		lines, err := recognizer.RecognizeLines(t.Context(), screenshotPath)
		// Then
		require.NoError(t, err)
		assert.Equal(t, []string{
			"8 Dic 2026",
			"Autobuses Del Norte", "-0,00 €", "Anulada",
			"Tren Ligero S.L.", "-2,40 €", "De tu salario flexibilizable", "Ahorras 0,89 €",
			"5 Dic 2026",
			"O", "Comedor Plaza", "-27,00 €", "De tu salario flexibilizable", "Ahorras 9,99 €",
			"O", "Panaderia - Centro", "-4,20 €", "Pago compartido", "Ahorras 1,55 €",
		}, textsOf(lines))
		for _, line := range lines {
			assert.True(t, 0 <= line.Left && line.Left < line.Right && line.Right <= 1, "%+v", line)
		}
		assert.Less(t, lines[9].Right, 0.2, "icon is in the left column")
		assert.Greater(t, lines[2].Left, 0.75, "amount is in the right column")
	})

	t.Run("should read a screenshot whose path has spaces and accents", func(t *testing.T) {
		t.Parallel()

		if os.Getenv("SKIP_INTEGRATION") == "true" {
			t.Skip("Skipping integration test")
		}
		// Given
		screenshot, err := os.ReadFile(cobeeExamplePath("spanish_one_day.png"))
		require.NoError(t, err)
		screenshotDirectory := t.TempDir()
		root, err := os.OpenRoot(screenshotDirectory)
		require.NoError(t, err)
		require.NoError(t, root.WriteFile("screen shot ñ.png", screenshot, 0o600))
		require.NoError(t, root.Close())
		screenshotPath := filepath.Join(screenshotDirectory, "screen shot ñ.png")
		// When
		lines, err := ocr.NewTextRecognizer().RecognizeLines(t.Context(), screenshotPath)
		// Then
		require.NoError(t, err)
		assert.Equal(t, "3 Dic 2026", textsOf(lines)[0])
	})

	t.Run("should fail when the screenshot does not exist", func(t *testing.T) {
		t.Parallel()
		// Given
		recognizer := ocr.NewTextRecognizer()
		// When
		_, err := recognizer.RecognizeLines(t.Context(), "does-not-exist.png")
		// Then
		require.ErrorContains(t, err, "fail to open file: stat does-not-exist.png: no such file or directory")
	})

	t.Run("should return the configured lines when nulled", func(t *testing.T) {
		t.Parallel()
		// Given
		configuredLines := []ocr.TextLine{
			{Text: "1 Dec 2026", Left: 0.05, Right: 0.22},
			{Text: "CAFE LUNA", Left: 0.18, Right: 0.4},
		}
		recognizer := ocr.CreateNull(configuredLines)
		// When
		lines, err := recognizer.RecognizeLines(t.Context(), "any.png")
		// Then
		require.NoError(t, err)
		assert.Equal(t, configuredLines, lines)
	})
}

func textsOf(lines []ocr.TextLine) []string {
	texts := make([]string, 0, len(lines))
	for _, line := range lines {
		texts = append(texts, line.Text)
	}

	return texts
}

func cobeeExamplePath(fileName string) string {
	return filepath.Join("..", "..", "tests", "utils", "examples", "cobee", fileName)
}
