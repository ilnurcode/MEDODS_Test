package recurrence

import (
	"fmt"
	"sort"
	"time"
)

const (
	DateLayout        = "2006-01-02"
	DefaultMaxTasks   = 366
	TypeDaily         = "daily"
	TypeMonthly       = "monthly"
	TypeSpecificDates = "specific_dates"
	TypeMonthParity   = "month_parity"
	ParityEven        = "even"
	ParityOdd         = "odd"
)

type Rule struct {
	Type         string
	StartDate    time.Time
	EndDate      time.Time
	IntervalDays int
	DayOfMonth   int
	Dates        []time.Time
	Parity       string
}

func ParseDate(value string) (time.Time, error) {
	parsed, err := time.Parse(DateLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("date must be in YYYY-MM-DD format")
	}

	return NormalizeDate(parsed), nil
}

func FormatDate(value time.Time) string {
	return NormalizeDate(value).Format(DateLayout)
}

func NormalizeDate(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func GenerateDates(rule Rule, limit int) ([]time.Time, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("limit must be positive")
	}

	switch rule.Type {
	case TypeDaily:
		return generateDaily(rule, limit)
	case TypeMonthly:
		return generateMonthly(rule, limit)
	case TypeSpecificDates:
		return generateSpecificDates(rule, limit)
	case TypeMonthParity:
		return generateMonthParity(rule, limit)
	default:
		return nil, fmt.Errorf("unsupported recurrence type")
	}
}

func generateDaily(rule Rule, limit int) ([]time.Time, error) {
	startDate, endDate, err := validateRange(rule.StartDate, rule.EndDate)
	if err != nil {
		return nil, err
	}

	if rule.IntervalDays < 1 {
		return nil, fmt.Errorf("interval_days must be greater than or equal to 1")
	}

	dates := make([]time.Time, 0)
	for date := startDate; !date.After(endDate); date = date.AddDate(0, 0, rule.IntervalDays) {
		if err := appendLimited(&dates, date, limit); err != nil {
			return nil, err
		}
	}

	return dates, nil
}

func generateMonthly(rule Rule, limit int) ([]time.Time, error) {
	startDate, endDate, err := validateRange(rule.StartDate, rule.EndDate)
	if err != nil {
		return nil, err
	}

	if rule.DayOfMonth < 1 || rule.DayOfMonth > 30 {
		return nil, fmt.Errorf("day_of_month must be between 1 and 30")
	}

	dates := make([]time.Time, 0)
	currentMonth := time.Date(startDate.Year(), startDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	lastMonth := time.Date(endDate.Year(), endDate.Month(), 1, 0, 0, 0, 0, time.UTC)

	for !currentMonth.After(lastMonth) {
		if rule.DayOfMonth <= daysInMonth(currentMonth.Year(), currentMonth.Month()) {
			date := time.Date(currentMonth.Year(), currentMonth.Month(), rule.DayOfMonth, 0, 0, 0, 0, time.UTC)
			if !date.Before(startDate) && !date.After(endDate) {
				if err := appendLimited(&dates, date, limit); err != nil {
					return nil, err
				}
			}
		}

		currentMonth = currentMonth.AddDate(0, 1, 0)
	}

	return dates, nil
}

func generateSpecificDates(rule Rule, limit int) ([]time.Time, error) {
	if len(rule.Dates) == 0 {
		return nil, fmt.Errorf("dates must contain at least one date")
	}

	unique := make(map[string]time.Time, len(rule.Dates))
	for _, rawDate := range rule.Dates {
		if rawDate.IsZero() {
			return nil, fmt.Errorf("dates must contain only valid dates")
		}

		date := NormalizeDate(rawDate)
		unique[FormatDate(date)] = date
	}

	keys := make([]string, 0, len(unique))
	for key := range unique {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	dates := make([]time.Time, 0, len(keys))
	for _, key := range keys {
		if err := appendLimited(&dates, unique[key], limit); err != nil {
			return nil, err
		}
	}

	return dates, nil
}

func generateMonthParity(rule Rule, limit int) ([]time.Time, error) {
	startDate, endDate, err := validateRange(rule.StartDate, rule.EndDate)
	if err != nil {
		return nil, err
	}

	if rule.Parity != ParityEven && rule.Parity != ParityOdd {
		return nil, fmt.Errorf("parity must be either even or odd")
	}

	dates := make([]time.Time, 0)
	for date := startDate; !date.After(endDate); date = date.AddDate(0, 0, 1) {
		isEven := date.Day()%2 == 0
		if (rule.Parity == ParityEven && isEven) || (rule.Parity == ParityOdd && !isEven) {
			if err := appendLimited(&dates, date, limit); err != nil {
				return nil, err
			}
		}
	}

	return dates, nil
}

func validateRange(startDate time.Time, endDate time.Time) (time.Time, time.Time, error) {
	if startDate.IsZero() {
		return time.Time{}, time.Time{}, fmt.Errorf("start_date is required")
	}

	if endDate.IsZero() {
		return time.Time{}, time.Time{}, fmt.Errorf("end_date is required")
	}

	startDate = NormalizeDate(startDate)
	endDate = NormalizeDate(endDate)
	if startDate.After(endDate) {
		return time.Time{}, time.Time{}, fmt.Errorf("start_date must be less than or equal to end_date")
	}

	return startDate, endDate, nil
}

func appendLimited(dates *[]time.Time, date time.Time, limit int) error {
	if len(*dates) >= limit {
		return fmt.Errorf("recurrence creates more than %d tasks", limit)
	}

	*dates = append(*dates, NormalizeDate(date))
	return nil
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
