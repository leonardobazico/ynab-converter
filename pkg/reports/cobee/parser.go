package cobee

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"ynabconverter/pkg/reports"
)

var (
	ErrMissingDate   = errors.New("transaction has no date header above it and no fallback date was given")
	ErrMissingAmount = errors.New("transaction has no amount")
	ErrInvalidDate   = errors.New("date header names a day that does not exist")
)

var (
	dateHeaderPattern = regexp.MustCompile(`^(\d{1,2})\s+(\p{L}{3})\.?\s+(\d{4})$`)
	// OCR reads Cobee's stylized minus sign as various characters, so any single non-digit sign counts as negative.
	amountPattern = regexp.MustCompile(`^(\D?)(\d{1,3}(?:[.,]\d{3})*|\d+)[.,](\d{2})$`)
	savingPattern = regexp.MustCompile(`^(Saved|Ahorras)\b`)
)

type pendingTransaction struct {
	merchant  string
	status    string
	amount    float32
	hasAmount bool
	date      time.Time
}

// ParseLines turns OCR text lines of a Cobee transaction list, in reading order, into transactions.
// It reads the English and Spanish app. Transactions above the first date header get fallbackDate;
// a zero fallbackDate means none.
func ParseLines(lines []string, fallbackDate time.Time) ([]reports.Transaction, error) {
	pendingTransactions, err := groupLines(lines, fallbackDate)
	if err != nil {
		return nil, err
	}

	transactions := []reports.Transaction{}
	for _, pending := range pendingTransactions {
		if isCancelled(pending.status) {
			continue
		}

		transaction, err := pending.toTransaction()
		if err != nil {
			return nil, err
		}

		transactions = append(transactions, transaction)
	}

	return transactions, nil
}

func groupLines(lines []string, fallbackDate time.Time) ([]*pendingTransaction, error) {
	currentDate := fallbackDate
	pendingTransactions := []*pendingTransaction{}

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		headerDate, err := parseDateHeader(line)
		if err != nil {
			return nil, err
		}

		if headerDate != nil {
			currentDate = *headerDate

			continue
		}

		if line == "" || savingPattern.MatchString(line) {
			continue
		}

		pendingTransactions = appendLine(pendingTransactions, line, currentDate)
	}

	return pendingTransactions, nil
}

func appendLine(pendingTransactions []*pendingTransaction, line string, date time.Time) []*pendingTransaction {
	last := lastOf(pendingTransactions)
	if amount, isAmount := parseAmount(line); isAmount && last != nil {
		last.amount = amount
		last.hasAmount = true

		return pendingTransactions
	}

	if last != nil && last.status == "" {
		last.status = line

		return pendingTransactions
	}

	return append(pendingTransactions, newPendingTransaction(line, date))
}

// parseDateHeader returns nil when the line is not a date header.
func parseDateHeader(line string) (*time.Time, error) {
	match := dateHeaderPattern.FindStringSubmatch(line)
	if match == nil {
		return nil, nil //nolint:nilnil // a line that is not a date header is not an error
	}

	month, isMonth := monthByAbbreviation(match[2])
	if !isMonth {
		return nil, nil //nolint:nilnil // a line that is not a date header is not an error
	}

	day, _ := strconv.Atoi(match[1])
	year, _ := strconv.Atoi(match[3])
	date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	if date.Day() != day {
		return nil, fmt.Errorf("%q: %w", line, ErrInvalidDate)
	}

	return &date, nil
}

func monthByAbbreviation(abbreviation string) (time.Month, bool) {
	months := map[string]time.Month{
		"jan": time.January, "ene": time.January,
		"feb": time.February,
		"mar": time.March,
		"apr": time.April, "abr": time.April,
		"may": time.May,
		"jun": time.June,
		"jul": time.July,
		"aug": time.August, "ago": time.August,
		"sep": time.September,
		"oct": time.October,
		"nov": time.November,
		"dec": time.December, "dic": time.December,
	}
	month, isMonth := months[strings.ToLower(abbreviation)]

	return month, isMonth
}

func parseAmount(line string) (float32, bool) {
	compact := strings.ReplaceAll(line, " ", "")
	if !strings.Contains(compact, "€") {
		return 0, false
	}

	match := amountPattern.FindStringSubmatch(strings.ReplaceAll(compact, "€", ""))
	if match == nil {
		return 0, false
	}

	sign, integerPart, cents := match[1], match[2], match[3]
	digits := strings.NewReplacer(".", "", ",", "").Replace(integerPart) + "." + cents
	amount, _ := strconv.ParseFloat(digits, 32)
	if sign != "" && sign != "+" {
		amount = -amount
	}

	return float32(amount), true
}

func isCancelled(status string) bool {
	return status == "Cancelled" || status == "Anulada"
}

func newPendingTransaction(merchant string, date time.Time) *pendingTransaction {
	return &pendingTransaction{merchant: merchant, status: "", amount: 0, hasAmount: false, date: date}
}

func lastOf(pendingTransactions []*pendingTransaction) *pendingTransaction {
	if len(pendingTransactions) == 0 {
		return nil
	}

	return pendingTransactions[len(pendingTransactions)-1]
}

func (pending *pendingTransaction) toTransaction() (reports.Transaction, error) {
	if !pending.hasAmount {
		return reports.Transaction{}, fmt.Errorf("%s: %w", pending.merchant, ErrMissingAmount)
	}

	if pending.date.IsZero() {
		return reports.Transaction{}, fmt.Errorf("%s: %w", pending.merchant, ErrMissingDate)
	}

	return reports.Transaction{
		Counterparty: pending.merchant,
		Description:  pending.status,
		Amount:       pending.amount,
		Datetime:     pending.date,
	}, nil
}
