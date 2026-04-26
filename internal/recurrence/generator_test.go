package recurrence

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestGenerateDatesDailyEveryDay(t *testing.T) {
	dates, err := GenerateDates(Rule{
		Type:         TypeDaily,
		StartDate:    date(2026, 5, 1),
		EndDate:      date(2026, 5, 3),
		IntervalDays: 1,
	}, DefaultMaxTasks)
	if err != nil {
		t.Fatalf("GenerateDates returned error: %v", err)
	}

	assertDates(t, dates, []string{"2026-05-01", "2026-05-02", "2026-05-03"})
}

func TestGenerateDatesDailyEveryTwoDays(t *testing.T) {
	dates, err := GenerateDates(Rule{
		Type:         TypeDaily,
		StartDate:    date(2026, 5, 1),
		EndDate:      date(2026, 5, 6),
		IntervalDays: 2,
	}, DefaultMaxTasks)
	if err != nil {
		t.Fatalf("GenerateDates returned error: %v", err)
	}

	assertDates(t, dates, []string{"2026-05-01", "2026-05-03", "2026-05-05"})
}

func TestGenerateDatesMonthlySkipsMissingDay(t *testing.T) {
	dates, err := GenerateDates(Rule{
		Type:       TypeMonthly,
		StartDate:  date(2026, 1, 1),
		EndDate:    date(2026, 3, 31),
		DayOfMonth: 30,
	}, DefaultMaxTasks)
	if err != nil {
		t.Fatalf("GenerateDates returned error: %v", err)
	}

	assertDates(t, dates, []string{"2026-01-30", "2026-03-30"})
}

func TestGenerateDatesSpecificDates(t *testing.T) {
	dates, err := GenerateDates(Rule{
		Type: TypeSpecificDates,
		Dates: []time.Time{
			date(2026, 5, 17),
			date(2026, 5, 3),
			date(2026, 5, 10),
		},
	}, DefaultMaxTasks)
	if err != nil {
		t.Fatalf("GenerateDates returned error: %v", err)
	}

	assertDates(t, dates, []string{"2026-05-03", "2026-05-10", "2026-05-17"})
}

func TestGenerateDatesSpecificDatesDeduplicates(t *testing.T) {
	dates, err := GenerateDates(Rule{
		Type: TypeSpecificDates,
		Dates: []time.Time{
			date(2026, 5, 10),
			date(2026, 5, 10),
			date(2026, 5, 3),
		},
	}, DefaultMaxTasks)
	if err != nil {
		t.Fatalf("GenerateDates returned error: %v", err)
	}

	assertDates(t, dates, []string{"2026-05-03", "2026-05-10"})
}

func TestGenerateDatesEvenDays(t *testing.T) {
	dates, err := GenerateDates(Rule{
		Type:      TypeMonthParity,
		StartDate: date(2026, 5, 1),
		EndDate:   date(2026, 5, 7),
		Parity:    ParityEven,
	}, DefaultMaxTasks)
	if err != nil {
		t.Fatalf("GenerateDates returned error: %v", err)
	}

	assertDates(t, dates, []string{"2026-05-02", "2026-05-04", "2026-05-06"})
}

func TestGenerateDatesOddDays(t *testing.T) {
	dates, err := GenerateDates(Rule{
		Type:      TypeMonthParity,
		StartDate: date(2026, 5, 1),
		EndDate:   date(2026, 5, 7),
		Parity:    ParityOdd,
	}, DefaultMaxTasks)
	if err != nil {
		t.Fatalf("GenerateDates returned error: %v", err)
	}

	assertDates(t, dates, []string{"2026-05-01", "2026-05-03", "2026-05-05", "2026-05-07"})
}

func TestGenerateDatesRejectsInvalidRange(t *testing.T) {
	_, err := GenerateDates(Rule{
		Type:         TypeDaily,
		StartDate:    date(2026, 5, 10),
		EndDate:      date(2026, 5, 1),
		IntervalDays: 1,
	}, DefaultMaxTasks)
	if err == nil || !strings.Contains(err.Error(), "start_date") {
		t.Fatalf("expected start_date error, got %v", err)
	}
}

func TestGenerateDatesRejectsInvalidDailyInterval(t *testing.T) {
	_, err := GenerateDates(Rule{
		Type:         TypeDaily,
		StartDate:    date(2026, 5, 1),
		EndDate:      date(2026, 5, 10),
		IntervalDays: 0,
	}, DefaultMaxTasks)
	if err == nil || !strings.Contains(err.Error(), "interval_days") {
		t.Fatalf("expected interval_days error, got %v", err)
	}
}

func TestGenerateDatesRejectsLimitExceeded(t *testing.T) {
	_, err := GenerateDates(Rule{
		Type:         TypeDaily,
		StartDate:    date(2026, 1, 1),
		EndDate:      date(2027, 1, 1),
		IntervalDays: 1,
	}, 10)
	if err == nil || !strings.Contains(err.Error(), "more than 10 tasks") {
		t.Fatalf("expected limit error, got %v", err)
	}
}

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func assertDates(t *testing.T, dates []time.Time, expected []string) {
	t.Helper()

	actual := make([]string, 0, len(dates))
	for _, item := range dates {
		actual = append(actual, FormatDate(item))
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("unexpected dates: got %v, want %v", actual, expected)
	}
}
