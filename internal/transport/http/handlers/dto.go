package handlers

import (
	"bytes"
	"encoding/json"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type createTaskRequest struct {
	Title       string                `json:"title"`
	Description string                `json:"description"`
	Status      taskdomain.Status     `json:"status"`
	DueDate     *string               `json:"dueDate,omitempty"`
	Recurrence  *recurrenceRequestDTO `json:"recurrence,omitempty"`
}

type updateTaskRequest struct {
	Title       string                             `json:"title"`
	Description string                             `json:"description"`
	Status      taskdomain.Status                  `json:"status"`
	DueDate     optionalValue[string]              `json:"dueDate,omitempty"`
	Recurrence  optionalValue[recurrenceRequestDTO] `json:"recurrence,omitempty"`
}

type recurrenceRequestDTO struct {
	Type          taskdomain.RecurrenceType `json:"type"`
	StartDate     string                    `json:"startDate"`
	IntervalDays  *int                      `json:"intervalDays,omitempty"`
	DayOfMonth    *int                      `json:"dayOfMonth,omitempty"`
	SpecificDates []string                  `json:"specificDates,omitempty"`
	OddEvenMode   *taskdomain.OddEvenMode   `json:"oddEvenMode,omitempty"`
	Enabled       *bool                     `json:"enabled,omitempty"`
}

type taskDTO struct {
	ID           int64           `json:"id"`
	Title        string          `json:"title"`
	Description  string          `json:"description"`
	Status       taskdomain.Status `json:"status"`
	DueDate      *string         `json:"dueDate,omitempty"`
	SourceTaskID *int64          `json:"sourceTaskId,omitempty"`
	Recurrence   *recurrenceDTO  `json:"recurrence,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type recurrenceDTO struct {
	Type          taskdomain.RecurrenceType `json:"type"`
	StartDate     string                    `json:"startDate"`
	IntervalDays  *int                      `json:"intervalDays,omitempty"`
	DayOfMonth    *int                      `json:"dayOfMonth,omitempty"`
	SpecificDates []string                  `json:"specificDates,omitempty"`
	OddEvenMode   *taskdomain.OddEvenMode   `json:"oddEvenMode,omitempty"`
	Enabled       bool                      `json:"enabled"`
}

type optionalValue[T any] struct {
	Set   bool
	Value *T
}

func (o *optionalValue[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.Value = nil
		return nil
	}

	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	o.Value = &value
	return nil
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:           task.ID,
		Title:        task.Title,
		Description:  task.Description,
		Status:       task.Status,
		DueDate:      formatDate(task.DueDate),
		SourceTaskID: task.SourceTaskID,
		Recurrence:   newRecurrenceDTO(task.Recurrence),
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    task.UpdatedAt,
	}
}

func newRecurrenceDTO(rule *taskdomain.RecurrenceRule) *recurrenceDTO {
	if rule == nil {
		return nil
	}

	specificDates := make([]string, 0, len(rule.SpecificDates))
	for _, date := range rule.SpecificDates {
		specificDates = append(specificDates, taskdomain.NormalizeDate(date).Format(time.DateOnly))
	}

	return &recurrenceDTO{
		Type:          rule.Type,
		StartDate:     taskdomain.NormalizeDate(rule.StartDate).Format(time.DateOnly),
		IntervalDays:  rule.IntervalDays,
		DayOfMonth:    rule.DayOfMonth,
		SpecificDates: specificDates,
		OddEvenMode:   rule.OddEvenMode,
		Enabled:       rule.Enabled,
	}
}

func formatDate(value *time.Time) *string {
	if value == nil {
		return nil
	}

	formatted := taskdomain.NormalizeDate(*value).Format(time.DateOnly)
	return &formatted
}
