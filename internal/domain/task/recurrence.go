package task

import (
	"fmt"
	"sort"
	"time"
)

type RecurrenceType string

const (
	RecurrenceTypeDaily         RecurrenceType = "daily"
	RecurrenceTypeMonthly       RecurrenceType = "monthly"
	RecurrenceTypeSpecificDates RecurrenceType = "specific_dates"
	RecurrenceTypeOddEven       RecurrenceType = "odd_even"
)

type OddEvenMode string

const (
	OddEvenModeOdd  OddEvenMode = "odd"
	OddEvenModeEven OddEvenMode = "even"
)

type RecurrenceRule struct {
	Type          RecurrenceType `json:"type"`
	StartDate     time.Time      `json:"start_date"`
	IntervalDays  *int           `json:"interval_days,omitempty"`
	DayOfMonth    *int           `json:"day_of_month,omitempty"`
	SpecificDates []time.Time    `json:"specific_dates,omitempty"`
	OddEvenMode   *OddEvenMode   `json:"odd_even_mode,omitempty"`
	Enabled       bool           `json:"enabled"`
}

func (t RecurrenceType) Valid() bool {
	switch t {
	case RecurrenceTypeDaily, RecurrenceTypeMonthly, RecurrenceTypeSpecificDates, RecurrenceTypeOddEven:
		return true
	default:
		return false
	}
}

func (m OddEvenMode) Valid() bool {
	switch m {
	case OddEvenModeOdd, OddEvenModeEven:
		return true
	default:
		return false
	}
}

func (r RecurrenceRule) Normalize() RecurrenceRule {
	r.StartDate = NormalizeDate(r.StartDate)

	if len(r.SpecificDates) > 0 {
		dates := make([]time.Time, 0, len(r.SpecificDates))
		for _, date := range r.SpecificDates {
			dates = append(dates, NormalizeDate(date))
		}

		sort.Slice(dates, func(i, j int) bool {
			return dates[i].Before(dates[j])
		})

		r.SpecificDates = dates
	}

	return r
}

func (r RecurrenceRule) Validate() error {
	r = r.Normalize()

	if !r.Type.Valid() {
		return fmt.Errorf("%w: unsupported type", ErrInvalidRecurrence)
	}

	if r.StartDate.IsZero() {
		return fmt.Errorf("%w: start_date is required", ErrInvalidRecurrence)
	}

	switch r.Type {
	case RecurrenceTypeDaily:
		if r.IntervalDays == nil {
			return fmt.Errorf("%w: interval_days is required for daily recurrence", ErrInvalidRecurrence)
		}

		if *r.IntervalDays < 1 {
			return fmt.Errorf("%w: interval_days must be greater than or equal to 1", ErrInvalidRecurrence)
		}

		if r.DayOfMonth != nil || len(r.SpecificDates) > 0 || r.OddEvenMode != nil {
			return fmt.Errorf("%w: daily recurrence does not allow day_of_month, specific_dates or odd_even_mode", ErrInvalidRecurrence)
		}
	case RecurrenceTypeMonthly:
		if r.DayOfMonth == nil {
			return fmt.Errorf("%w: day_of_month is required for monthly recurrence", ErrInvalidRecurrence)
		}

		if *r.DayOfMonth < 1 || *r.DayOfMonth > 30 {
			return fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidRecurrence)
		}

		if r.IntervalDays != nil || len(r.SpecificDates) > 0 || r.OddEvenMode != nil {
			return fmt.Errorf("%w: monthly recurrence does not allow interval_days, specific_dates or odd_even_mode", ErrInvalidRecurrence)
		}
	case RecurrenceTypeSpecificDates:
		if len(r.SpecificDates) == 0 {
			return fmt.Errorf("%w: specific_dates must not be empty", ErrInvalidRecurrence)
		}

		seen := make(map[string]struct{}, len(r.SpecificDates))
		for _, date := range r.SpecificDates {
			if date.Before(r.StartDate) {
				return fmt.Errorf("%w: specific_dates must be on or after start_date", ErrInvalidRecurrence)
			}

			key := date.Format(time.DateOnly)
			if _, exists := seen[key]; exists {
				return fmt.Errorf("%w: specific_dates must not contain duplicates", ErrInvalidRecurrence)
			}

			seen[key] = struct{}{}
		}

		if r.IntervalDays != nil || r.DayOfMonth != nil || r.OddEvenMode != nil {
			return fmt.Errorf("%w: specific_dates recurrence does not allow interval_days, day_of_month or odd_even_mode", ErrInvalidRecurrence)
		}
	case RecurrenceTypeOddEven:
		if r.OddEvenMode == nil {
			return fmt.Errorf("%w: odd_even_mode is required for odd_even recurrence", ErrInvalidRecurrence)
		}

		if !r.OddEvenMode.Valid() {
			return fmt.Errorf("%w: odd_even_mode must be odd or even", ErrInvalidRecurrence)
		}

		if r.IntervalDays != nil || r.DayOfMonth != nil || len(r.SpecificDates) > 0 {
			return fmt.Errorf("%w: odd_even recurrence does not allow interval_days, day_of_month or specific_dates", ErrInvalidRecurrence)
		}
	}

	return nil
}

func (r RecurrenceRule) OccursOn(date time.Time) bool {
	r = r.Normalize()
	target := NormalizeDate(date)

	if !r.Enabled || r.StartDate.IsZero() || target.IsZero() {
		return false
	}

	if target.Before(r.StartDate) {
		return false
	}

	switch r.Type {
	case RecurrenceTypeDaily:
		if r.IntervalDays == nil || *r.IntervalDays < 1 {
			return false
		}

		diffDays := int(target.Sub(r.StartDate).Hours() / 24)
		return diffDays%*r.IntervalDays == 0
	case RecurrenceTypeMonthly:
		if r.DayOfMonth == nil {
			return false
		}

		return target.Day() == *r.DayOfMonth
	case RecurrenceTypeSpecificDates:
		for _, specificDate := range r.SpecificDates {
			if target.Equal(specificDate) {
				return true
			}
		}

		return false
	case RecurrenceTypeOddEven:
		if r.OddEvenMode == nil {
			return false
		}

		if *r.OddEvenMode == OddEvenModeOdd {
			return target.Day()%2 == 1
		}

		return target.Day()%2 == 0
	default:
		return false
	}
}

func NormalizeDate(value time.Time) time.Time {
	if value.IsZero() {
		return time.Time{}
	}

	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}
