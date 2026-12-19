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

	t.Run("should parse english transactions and skip cancelled ones", func(t *testing.T) {
		t.Parallel()
		// Arrange
		lines := []string{
			"CAFE LUNA", "-€12.00",
			"Paid from delivery", "Saved €4.44",
			"CITY BUS", "€0.00",
			"Cancelled",
			"PIZZERIA NOVE", "-€28.00",
			"Paid from delivery", "Saved €10.36",
		}
		fallbackDate := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
		// Act
		transactions, err := cobee.ParseLines(lines, fallbackDate)
		// Assert
		require.NoError(t, err)
		assert.Equal(t, []reports.Transaction{
			{Counterparty: "CAFE LUNA", Description: "Paid from delivery", Amount: -12, Datetime: fallbackDate},
			{Counterparty: "PIZZERIA NOVE", Description: "Paid from delivery", Amount: -28, Datetime: fallbackDate},
		}, transactions)
	})

	t.Run("should parse spanish transactions and skip cancelled ones", func(t *testing.T) {
		t.Parallel()
		// Arrange
		lines := []string{
			"7 Dic 2026",
			"Autobuses Norte", "-0,00 €", "Anulada",
			"Tren Ligero S.L.", "-1,50 €", "De tu salario flexibilizable", "Ahorras 0,56 €",
			"4 Dic 2026",
			"Panaderia - Centro", "-3,00 €", "Pago compartido", "Ahorras 1,11 €",
		}
		// Act
		transactions, err := cobee.ParseLines(lines, time.Time{})
		// Assert
		require.NoError(t, err)
		assert.Equal(t, []reports.Transaction{
			{
				Counterparty: "Tren Ligero S.L.",
				Description:  "De tu salario flexibilizable",
				Amount:       -1.5,
				Datetime:     time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC),
			},
			{
				Counterparty: "Panaderia - Centro",
				Description:  "Pago compartido",
				Amount:       -3,
				Datetime:     time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC),
			},
		}, transactions)
	})

	t.Run("should use the fallback date only before the first date header", func(t *testing.T) {
		t.Parallel()
		// Arrange
		lines := []string{
			"CAFE LUNA", "-€12.00", "Paid from delivery",
			"1 Dec 2026",
			"PIZZERIA NOVE", "-€28.00", "Paid from delivery",
		}
		fallbackDate := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
		// Act
		transactions, err := cobee.ParseLines(lines, fallbackDate)
		// Assert
		require.NoError(t, err)
		assert.Equal(t, fallbackDate, transactions[0].Datetime)
		assert.Equal(t, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), transactions[1].Datetime)
	})

	t.Run("should parse amounts", func(t *testing.T) {
		t.Parallel()

		amountCases := []struct {
			line   string
			amount float32
		}{
			{line: "-€12.00", amount: -12},
			{line: "•€12.00", amount: -12},
			{line: "−€12.00", amount: -12},
			{line: "€50.00", amount: 50},
			{line: "+€5.00", amount: 5},
			{line: "-€1,234.56", amount: -1234.56},
			{line: "-€1234.56", amount: -1234.56},
			{line: "-22,80 €", amount: -22.8},
			{line: "-22,80€", amount: -22.8},
			{line: "- 3,00 €", amount: -3},
			{line: "-1.234,56 €", amount: -1234.56},
			{line: "-0,05 €", amount: -0.05},
			{line: "10,00 €", amount: 10},
		}
		for _, amountCase := range amountCases {
			t.Run(amountCase.line, func(t *testing.T) {
				t.Parallel()
				// Arrange
				lines := []string{"1 Dec 2026", "SHOP", amountCase.line, "Paid"}
				// Act
				transactions, err := cobee.ParseLines(lines, time.Time{})
				// Assert
				require.NoError(t, err)
				assert.InDelta(t, amountCase.amount, transactions[0].Amount, 0.001)
			})
		}
	})

	t.Run("should parse date headers", func(t *testing.T) {
		t.Parallel()

		dateCases := []struct {
			line string
			date time.Time
		}{
			{line: "1 Dec 2026", date: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)},
			{line: "31 Dic 2026", date: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)},
			{line: "1 Jan 2027", date: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)},
			{line: "2 Ene 2027", date: time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)},
			{line: "15 Ago 2026", date: time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)},
			{line: "3 Abr 2026", date: time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC)},
			{line: "29 Feb 2028", date: time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC)},
			{line: "1 dic 2026", date: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)},
			{line: "05 May 2026", date: time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC)},
		}
		for _, dateCase := range dateCases {
			t.Run(dateCase.line, func(t *testing.T) {
				t.Parallel()
				// Arrange
				lines := []string{dateCase.line, "SHOP", "-€1.00", "Paid"}
				// Act
				transactions, err := cobee.ParseLines(lines, time.Time{})
				// Assert
				require.NoError(t, err)
				assert.Equal(t, dateCase.date, transactions[0].Datetime)
			})
		}
	})

	t.Run("should fail on a date header for a day that does not exist", func(t *testing.T) {
		t.Parallel()

		for _, line := range []string{"30 Feb 2026", "29 Feb 2027", "32 Dic 2026", "0 Dec 2026"} {
			t.Run(line, func(t *testing.T) {
				t.Parallel()
				// Arrange
				lines := []string{line, "SHOP", "-€1.00", "Paid"}
				// Act
				_, err := cobee.ParseLines(lines, time.Time{})
				// Assert
				require.ErrorIs(t, err, cobee.ErrInvalidDate)
			})
		}
	})

	t.Run("should fail when a transaction has no date and no fallback date", func(t *testing.T) {
		t.Parallel()
		// Arrange
		lines := []string{"CAFE LUNA", "-€12.00", "Paid from delivery"}
		// Act
		_, err := cobee.ParseLines(lines, time.Time{})
		// Assert
		require.ErrorIs(t, err, cobee.ErrMissingDate)
	})

	t.Run("should fail when a transaction has no amount", func(t *testing.T) {
		t.Parallel()
		// Arrange
		lines := []string{"1 Dec 2026", "CAFE LUNA", "Paid from delivery"}
		// Act
		_, err := cobee.ParseLines(lines, time.Time{})
		// Assert
		require.ErrorIs(t, err, cobee.ErrMissingAmount)
	})

	t.Run("should return no transactions when there are no lines", func(t *testing.T) {
		t.Parallel()
		// Act
		transactions, err := cobee.ParseLines([]string{}, time.Time{})
		// Assert
		require.NoError(t, err)
		assert.Empty(t, transactions)
	})
}
