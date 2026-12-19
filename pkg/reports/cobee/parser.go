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
)

const (
	dateHeaderLayout = "2 Jan 2006"
	cancelledStatus  = "Cancelled"
)

// OCR reads Cobee's stylized minus sign as various characters, so any single sign before the euro counts as negative.
var (
	amountPattern = regexp.MustCompile(`^(\S?)\s*€\s*([\d,]+\.\d{2})$`)
	savedPattern  = regexp.MustCompile(`^Saved\s*€`)
)

type pendingTransaction struct {
	merchant  string
	status    string
	amount    float32
	hasAmount bool
	date      time.Time
}

// ParseLines turns OCR text lines of a Cobee transaction list, in reading order, into transactions.
// Transactions above the first date header get fallbackDate; a zero fallbackDate means none.
func ParseLines(lines []string, fallbackDate time.Time) ([]reports.Transaction, error) {
	pendingTransactions, err := groupLines(lines, fallbackDate)
	if err != nil {
		return nil, err
	}

	transactions := []reports.Transaction{}
	for _, pending := range pendingTransactions {
		if pending.status == cancelledStatus {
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
		if date, err := time.Parse(dateHeaderLayout, line); err == nil {
			currentDate = date

			continue
		}

		if savedPattern.MatchString(line) || line == "" {
			continue
		}

		last := lastOf(pendingTransactions)
		if match := amountPattern.FindStringSubmatch(line); match != nil && last != nil {
			if err := last.setAmount(match[1], match[2]); err != nil {
				return nil, err
			}

			continue
		}

		if last != nil && last.status == "" {
			last.status = line

			continue
		}

		pendingTransactions = append(pendingTransactions, newPendingTransaction(line, currentDate))
	}

	return pendingTransactions, nil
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

func (pending *pendingTransaction) setAmount(sign, digits string) error {
	amount, err := strconv.ParseFloat(strings.ReplaceAll(digits, ",", ""), 32)
	if err != nil {
		return fmt.Errorf("error parsing amount of %s: %w", pending.merchant, err)
	}

	pending.amount = float32(amount)
	if sign != "" {
		pending.amount = -pending.amount
	}

	pending.hasAmount = true

	return nil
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
