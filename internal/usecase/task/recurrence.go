package task

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

const generationHorizonDays = 30

func GenerateOccurrences(rule taskdomain.RecurrenceRule, from, to time.Time) []time.Time {
	rule = rule.Normalize()
	from = taskdomain.NormalizeDate(from)
	to = taskdomain.NormalizeDate(to)

	if err := rule.Validate(); err != nil {
		return nil
	}

	if from.IsZero() || to.IsZero() || to.Before(from) {
		return nil
	}

	if from.Before(rule.StartDate) {
		from = rule.StartDate
	}

	occurrences := make([]time.Time, 0)
	for current := from; !current.After(to); current = current.AddDate(0, 0, 1) {
		if rule.OccursOn(current) {
			occurrences = append(occurrences, current)
		}
	}

	return occurrences
}
