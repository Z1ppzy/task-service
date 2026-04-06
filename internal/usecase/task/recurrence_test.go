package task

import (
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

func TestGenerateOccurrencesDaily(t *testing.T) {
	occurrences := GenerateOccurrences(taskdomain.RecurrenceRule{
		Type:         taskdomain.RecurrenceTypeDaily,
		StartDate:    usecaseTestDate(2026, time.April, 6),
		IntervalDays: usecaseIntPtr(2),
		Enabled:      true,
	}, usecaseTestDate(2026, time.April, 6), usecaseTestDate(2026, time.April, 12))

	if len(occurrences) != 4 {
		t.Fatalf("expected 4 occurrences, got %d", len(occurrences))
	}

	want := []time.Time{
		usecaseTestDate(2026, time.April, 6),
		usecaseTestDate(2026, time.April, 8),
		usecaseTestDate(2026, time.April, 10),
		usecaseTestDate(2026, time.April, 12),
	}

	for i := range want {
		if !occurrences[i].Equal(want[i]) {
			t.Fatalf("occurrence[%d] = %s, want %s", i, occurrences[i].Format(time.DateOnly), want[i].Format(time.DateOnly))
		}
	}
}

func TestGenerateOccurrencesStartsFromRuleStartDate(t *testing.T) {
	occurrences := GenerateOccurrences(taskdomain.RecurrenceRule{
		Type:       taskdomain.RecurrenceTypeMonthly,
		StartDate:  usecaseTestDate(2026, time.April, 20),
		DayOfMonth: usecaseIntPtr(15),
		Enabled:    true,
	}, usecaseTestDate(2026, time.April, 1), usecaseTestDate(2026, time.May, 31))

	if len(occurrences) != 1 {
		t.Fatalf("expected 1 occurrence, got %d", len(occurrences))
	}

	if !occurrences[0].Equal(usecaseTestDate(2026, time.May, 15)) {
		t.Fatalf("unexpected occurrence: %s", occurrences[0].Format(time.DateOnly))
	}
}

func TestGenerateOccurrencesInvalidRuleReturnsEmpty(t *testing.T) {
	occurrences := GenerateOccurrences(taskdomain.RecurrenceRule{
		Type:      taskdomain.RecurrenceTypeSpecificDates,
		StartDate: usecaseTestDate(2026, time.April, 6),
		Enabled:   true,
	}, usecaseTestDate(2026, time.April, 6), usecaseTestDate(2026, time.April, 12))

	if len(occurrences) != 0 {
		t.Fatalf("expected no occurrences, got %d", len(occurrences))
	}
}

func usecaseTestDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func usecaseIntPtr(value int) *int {
	return &value
}
