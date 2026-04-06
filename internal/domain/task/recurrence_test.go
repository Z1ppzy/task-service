package task

import (
	"errors"
	"testing"
	"time"
)

func TestRecurrenceRuleValidate(t *testing.T) {
	tests := []struct {
		name    string
		rule    RecurrenceRule
		wantErr bool
	}{
		{
			name: "daily valid",
			rule: RecurrenceRule{
				Type:         RecurrenceTypeDaily,
				StartDate:    testDate(2026, time.April, 6),
				IntervalDays: intPtr(2),
				Enabled:      true,
			},
		},
		{
			name: "monthly rejects 31st day",
			rule: RecurrenceRule{
				Type:       RecurrenceTypeMonthly,
				StartDate:  testDate(2026, time.April, 6),
				DayOfMonth: intPtr(31),
				Enabled:    true,
			},
			wantErr: true,
		},
		{
			name: "specific dates reject duplicates",
			rule: RecurrenceRule{
				Type:      RecurrenceTypeSpecificDates,
				StartDate: testDate(2026, time.April, 6),
				SpecificDates: []time.Time{
					testDate(2026, time.April, 10),
					testDate(2026, time.April, 10),
				},
				Enabled: true,
			},
			wantErr: true,
		},
		{
			name: "odd even rejects interval",
			rule: RecurrenceRule{
				Type:         RecurrenceTypeOddEven,
				StartDate:    testDate(2026, time.April, 6),
				IntervalDays: intPtr(1),
				OddEvenMode:  oddEvenPtr(OddEvenModeOdd),
				Enabled:      true,
			},
			wantErr: true,
		},
		{
			name: "specific dates reject dates before start date",
			rule: RecurrenceRule{
				Type:      RecurrenceTypeSpecificDates,
				StartDate: testDate(2026, time.April, 6),
				SpecificDates: []time.Time{
					testDate(2026, time.April, 5),
				},
				Enabled: true,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.rule.Validate()
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidRecurrence) {
					t.Fatalf("expected ErrInvalidRecurrence, got %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestRecurrenceRuleOccursOn(t *testing.T) {
	tests := []struct {
		name string
		rule RecurrenceRule
		date time.Time
		want bool
	}{
		{
			name: "daily every 2 days matches aligned date",
			rule: RecurrenceRule{
				Type:         RecurrenceTypeDaily,
				StartDate:    testDate(2026, time.April, 6),
				IntervalDays: intPtr(2),
				Enabled:      true,
			},
			date: testDate(2026, time.April, 8),
			want: true,
		},
		{
			name: "daily every 2 days skips non aligned date",
			rule: RecurrenceRule{
				Type:         RecurrenceTypeDaily,
				StartDate:    testDate(2026, time.April, 6),
				IntervalDays: intPtr(2),
				Enabled:      true,
			},
			date: testDate(2026, time.April, 9),
			want: false,
		},
		{
			name: "monthly matches exact day of month",
			rule: RecurrenceRule{
				Type:       RecurrenceTypeMonthly,
				StartDate:  testDate(2026, time.April, 6),
				DayOfMonth: intPtr(15),
				Enabled:    true,
			},
			date: testDate(2026, time.May, 15),
			want: true,
		},
		{
			name: "specific dates matches listed date",
			rule: RecurrenceRule{
				Type:      RecurrenceTypeSpecificDates,
				StartDate: testDate(2026, time.April, 6),
				SpecificDates: []time.Time{
					testDate(2026, time.April, 8),
					testDate(2026, time.April, 12),
				},
				Enabled: true,
			},
			date: testDate(2026, time.April, 12),
			want: true,
		},
		{
			name: "odd mode matches odd days only",
			rule: RecurrenceRule{
				Type:        RecurrenceTypeOddEven,
				StartDate:   testDate(2026, time.April, 6),
				OddEvenMode: oddEvenPtr(OddEvenModeOdd),
				Enabled:     true,
			},
			date: testDate(2026, time.April, 7),
			want: true,
		},
		{
			name: "even mode rejects odd day",
			rule: RecurrenceRule{
				Type:        RecurrenceTypeOddEven,
				StartDate:   testDate(2026, time.April, 6),
				OddEvenMode: oddEvenPtr(OddEvenModeEven),
				Enabled:     true,
			},
			date: testDate(2026, time.April, 7),
			want: false,
		},
		{
			name: "date before start does not match",
			rule: RecurrenceRule{
				Type:         RecurrenceTypeDaily,
				StartDate:    testDate(2026, time.April, 6),
				IntervalDays: intPtr(1),
				Enabled:      true,
			},
			date: testDate(2026, time.April, 5),
			want: false,
		},
		{
			name: "disabled rule never matches",
			rule: RecurrenceRule{
				Type:         RecurrenceTypeDaily,
				StartDate:    testDate(2026, time.April, 6),
				IntervalDays: intPtr(1),
				Enabled:      false,
			},
			date: testDate(2026, time.April, 6),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.rule.OccursOn(tt.date)
			if got != tt.want {
				t.Fatalf("OccursOn() = %v, want %v", got, tt.want)
			}
		})
	}
}

func testDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func intPtr(value int) *int {
	return &value
}

func oddEvenPtr(value OddEvenMode) *OddEvenMode {
	return &value
}
