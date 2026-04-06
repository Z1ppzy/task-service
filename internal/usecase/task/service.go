package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()
	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		DueDate:     cloneTimePtr(normalized.DueDate),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	if normalized.Recurrence == nil {
		return created, nil
	}

	if err := s.repo.UpsertRecurrence(ctx, created.ID, normalized.Recurrence); err != nil {
		_ = s.repo.Delete(ctx, created.ID)
		return nil, err
	}

	return s.repo.GetByID(ctx, created.ID)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	if existing.IsGenerated() && normalized.RecurrenceSet {
		return nil, fmt.Errorf("%w: generated task recurrence cannot be updated", ErrInvalidInput)
	}

	resultingDueDate := cloneTimePtr(existing.DueDate)
	if normalized.DueDateSet {
		resultingDueDate = cloneTimePtr(normalized.DueDate)
	}

	resultingRecurrence := existing.Recurrence
	if normalized.RecurrenceSet {
		resultingRecurrence = normalized.Recurrence
	}

	if resultingDueDate != nil && resultingRecurrence != nil {
		return nil, fmt.Errorf("%w: due_date must be empty for recurring task templates", ErrInvalidInput)
	}

	updated, err := s.repo.Update(ctx, &taskdomain.Task{
		ID:           id,
		Title:        normalized.Title,
		Description:  normalized.Description,
		Status:       normalized.Status,
		DueDate:      cloneTimePtr(resultingDueDate),
		SourceTaskID: existing.SourceTaskID,
		UpdatedAt:    s.now(),
	})
	if err != nil {
		return nil, err
	}

	if updated.IsGenerated() {
		return updated, nil
	}

	if existing.Recurrence != nil || normalized.Recurrence != nil {
		if err := s.repo.DeleteGeneratedFromDate(ctx, id, taskdomain.NormalizeDate(s.now())); err != nil {
			return nil, err
		}
	}

	if normalized.RecurrenceSet {
		if normalized.Recurrence == nil {
			if err := s.repo.DeleteRecurrence(ctx, id); err != nil {
				return nil, err
			}
		} else {
			if err := s.repo.UpsertRecurrence(ctx, id, normalized.Recurrence); err != nil {
				return nil, err
			}
		}
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	if err := s.syncRecurringTasks(ctx); err != nil {
		return nil, err
	}

	return s.repo.List(ctx)
}

func (s *Service) syncRecurringTasks(ctx context.Context) error {
	templates, err := s.repo.ListRecurringTasks(ctx)
	if err != nil {
		return err
	}

	from := taskdomain.NormalizeDate(s.now())
	to := from.AddDate(0, 0, generationHorizonDays)
	generatedAt := s.now()

	for i := range templates {
		template := templates[i]
		if template.Recurrence == nil || !template.Recurrence.Enabled {
			continue
		}

		occurrences := GenerateOccurrences(*template.Recurrence, from, to)
		for _, occurrence := range occurrences {
			occurrenceDate := occurrence
			sourceTaskID := template.ID
			if err := s.repo.CreateGeneratedIfNotExists(ctx, &taskdomain.Task{
				Title:        template.Title,
				Description:  template.Description,
				Status:       template.Status,
				DueDate:      &occurrenceDate,
				SourceTaskID: &sourceTaskID,
				CreatedAt:    generatedAt,
				UpdatedAt:    generatedAt,
			}); err != nil {
				return err
			}
		}
	}

	return nil
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.DueDate != nil {
		normalizedDueDate := taskdomain.NormalizeDate(*input.DueDate)
		input.DueDate = &normalizedDueDate
	}

	if input.Recurrence != nil {
		normalizedRule := input.Recurrence.Normalize()
		if err := normalizedRule.Validate(); err != nil {
			return CreateInput{}, fmt.Errorf("%w: %s", ErrInvalidInput, err.Error())
		}

		if input.DueDate != nil {
			return CreateInput{}, fmt.Errorf("%w: due_date must be empty for recurring task templates", ErrInvalidInput)
		}

		input.Recurrence = &normalizedRule
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.DueDateSet && input.DueDate != nil {
		normalizedDueDate := taskdomain.NormalizeDate(*input.DueDate)
		input.DueDate = &normalizedDueDate
	}

	if input.RecurrenceSet && input.Recurrence != nil {
		normalizedRule := input.Recurrence.Normalize()
		if err := normalizedRule.Validate(); err != nil {
			return UpdateInput{}, fmt.Errorf("%w: %s", ErrInvalidInput, err.Error())
		}

		input.Recurrence = &normalizedRule
	}

	return input, nil
}

func cloneTimePtr(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}

	cloned := *value
	return &cloned
}
