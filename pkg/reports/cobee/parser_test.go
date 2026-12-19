package cobee_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"ynabconverter/pkg/reports"
	"ynabconverter/pkg/reports/cobee"
)

func TestParseLines(t *testing.T) {
	t.Parallel()

	t.Run("should parse paid transactions and skip cancelled ones", func(t *testing.T) {
		t.Parallel()
		// Arrange
		lines := []string{
			"SALA APOLO", "•€12.00",
			"Paid from delivery", "Saved €4.44",
			"TMB BUS TRANSIT", "€0.00",
			"Cancelled",
			"REFUGIO DE LOS 33", "-€28.00",
			"Paid from delivery", "Saved €10.36",
		}
		fallbackDate := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
		// Act
		transactions, err := cobee.ParseLines(lines, fallbackDate)
		// Assert
		require.NoError(t, err)
		assert.Equal(t, []reports.Transaction{
			{Counterparty: "SALA APOLO", Description: "Paid from delivery", Amount: -12, Datetime: fallbackDate},
			{Counterparty: "REFUGIO DE LOS 33", Description: "Paid from delivery", Amount: -28, Datetime: fallbackDate},
		}, transactions)
	})

	t.Run("should date transactions by the date header above them", func(t *testing.T) {
		t.Parallel()
		// Arrange
		lines := []string{
			"2 Dec 2026",
			"SALA APOLO", "-€1,012.50", "Paid from delivery",
			"1 Dec 2026",
			"REFUGIO DE LOS 33", "-€28.00", "Paid from restaurant",
		}
		// Act
		transactions, err := cobee.ParseLines(lines, time.Time{})
		// Assert
		require.NoError(t, err)
		assert.Equal(t, []reports.Transaction{
			{
				Counterparty: "SALA APOLO",
				Description:  "Paid from delivery",
				Amount:       -1012.5,
				Datetime:     time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC),
			},
			{
				Counterparty: "REFUGIO DE LOS 33",
				Description:  "Paid from restaurant",
				Amount:       -28,
				Datetime:     time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			},
		}, transactions)
	})

	t.Run("should treat an amount without sign as income", func(t *testing.T) {
		t.Parallel()
		// Arrange
		lines := []string{"1 Dec 2026", "COBEE", "€50.00", "Top up"}
		// Act
		transactions, err := cobee.ParseLines(lines, time.Time{})
		// Assert
		require.NoError(t, err)
		assert.InDelta(t, 50, transactions[0].Amount, 0.001)
	})

	t.Run("should fail when a transaction has no date and no fallback date", func(t *testing.T) {
		t.Parallel()
		// Arrange
		lines := []string{"SALA APOLO", "-€12.00", "Paid from delivery"}
		// Act
		_, err := cobee.ParseLines(lines, time.Time{})
		// Assert
		require.ErrorIs(t, err, cobee.ErrMissingDate)
	})

	t.Run("should fail when a transaction has no amount", func(t *testing.T) {
		t.Parallel()
		// Arrange
		lines := []string{"1 Dec 2026", "SALA APOLO", "Paid from delivery"}
		// Act
		_, err := cobee.ParseLines(lines, time.Time{})
		// Assert
		require.ErrorIs(t, err, cobee.ErrMissingAmount)
	})
}
