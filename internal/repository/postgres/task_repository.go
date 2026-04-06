package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (title, description, status, due_date, source_task_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, title, description, status, due_date, source_task_id, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.DueDate, task.SourceTaskID, task.CreatedAt, task.UpdatedAt)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, due_date, source_task_id, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return r.enrichTask(ctx, found)
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			due_date = $4,
			updated_at = $5
		WHERE id = $6
		RETURNING id, title, description, status, due_date, source_task_id, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.DueDate, task.UpdatedAt, task.ID)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, due_date, source_task_id, created_at, updated_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		task, err = r.enrichTask(ctx, task)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *Repository) UpsertRecurrence(ctx context.Context, taskID int64, rule *taskdomain.RecurrenceRule) error {
	specificDates, err := marshalSpecificDates(rule.SpecificDates)
	if err != nil {
		return err
	}

	const query = `
		INSERT INTO task_recurrence_rules (task_id, type, start_date, interval_days, day_of_month, specific_dates, odd_even_mode, enabled)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (task_id) DO UPDATE
		SET type = EXCLUDED.type,
			start_date = EXCLUDED.start_date,
			interval_days = EXCLUDED.interval_days,
			day_of_month = EXCLUDED.day_of_month,
			specific_dates = EXCLUDED.specific_dates,
			odd_even_mode = EXCLUDED.odd_even_mode,
			enabled = EXCLUDED.enabled
	`

	_, err = r.pool.Exec(
		ctx,
		query,
		taskID,
		rule.Type,
		rule.StartDate,
		rule.IntervalDays,
		rule.DayOfMonth,
		specificDates,
		rule.OddEvenMode,
		rule.Enabled,
	)
	return err
}

func (r *Repository) DeleteRecurrence(ctx context.Context, taskID int64) error {
	const query = `DELETE FROM task_recurrence_rules WHERE task_id = $1`

	_, err := r.pool.Exec(ctx, query, taskID)
	return err
}

func (r *Repository) ListRecurringTasks(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT task_id
		FROM task_recurrence_rules
		WHERE enabled = TRUE
		ORDER BY task_id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		var taskID int64
		if err := rows.Scan(&taskID); err != nil {
			return nil, err
		}

		task, err := r.GetByID(ctx, taskID)
		if err != nil {
			if errors.Is(err, taskdomain.ErrNotFound) {
				continue
			}

			return nil, err
		}

		if task.IsGenerated() {
			continue
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *Repository) CreateGeneratedIfNotExists(ctx context.Context, task *taskdomain.Task) error {
	if task.DueDate == nil || task.SourceTaskID == nil {
		return fmt.Errorf("generated task requires due_date and source_task_id")
	}

	const query = `
		INSERT INTO tasks (title, description, status, due_date, source_task_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (source_task_id, due_date) WHERE source_task_id IS NOT NULL DO NOTHING
	`

	_, err := r.pool.Exec(ctx, query, task.Title, task.Description, task.Status, task.DueDate, task.SourceTaskID, task.CreatedAt, task.UpdatedAt)
	return err
}

func (r *Repository) DeleteGeneratedFromDate(ctx context.Context, sourceTaskID int64, from time.Time) error {
	const query = `
		DELETE FROM tasks
		WHERE source_task_id = $1 AND due_date >= $2
	`

	_, err := r.pool.Exec(ctx, query, sourceTaskID, taskdomain.NormalizeDate(from))
	return err
}

func (r *Repository) enrichTask(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	if task.IsGenerated() {
		return task, nil
	}

	rule, err := r.getRecurrenceByTaskID(ctx, task.ID)
	if err != nil {
		return nil, err
	}

	task.Recurrence = rule
	return task, nil
}

func (r *Repository) getRecurrenceByTaskID(ctx context.Context, taskID int64) (*taskdomain.RecurrenceRule, error) {
	const query = `
		SELECT type, start_date, interval_days, day_of_month, specific_dates, odd_even_mode, enabled
		FROM task_recurrence_rules
		WHERE task_id = $1
	`

	var (
		rawType         string
		startDate       time.Time
		intervalDays    *int
		dayOfMonth      *int
		specificDates   []byte
		rawOddEvenMode  *string
		enabled         bool
	)

	err := r.pool.QueryRow(ctx, query, taskID).Scan(
		&rawType,
		&startDate,
		&intervalDays,
		&dayOfMonth,
		&specificDates,
		&rawOddEvenMode,
		&enabled,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	parsedDates, err := unmarshalSpecificDates(specificDates)
	if err != nil {
		return nil, err
	}

	var oddEvenMode *taskdomain.OddEvenMode
	if rawOddEvenMode != nil {
		mode := taskdomain.OddEvenMode(*rawOddEvenMode)
		oddEvenMode = &mode
	}

	rule := &taskdomain.RecurrenceRule{
		Type:          taskdomain.RecurrenceType(rawType),
		StartDate:     taskdomain.NormalizeDate(startDate),
		IntervalDays:  intervalDays,
		DayOfMonth:    dayOfMonth,
		SpecificDates: parsedDates,
		OddEvenMode:   oddEvenMode,
		Enabled:       enabled,
	}

	return rule, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task         taskdomain.Task
		status       string
		dueDate      *time.Time
		sourceTaskID *int64
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&dueDate,
		&sourceTaskID,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.SourceTaskID = sourceTaskID
	if dueDate != nil {
		normalized := taskdomain.NormalizeDate(*dueDate)
		task.DueDate = &normalized
	}

	return &task, nil
}

func marshalSpecificDates(dates []time.Time) ([]byte, error) {
	if len(dates) == 0 {
		return nil, nil
	}

	serialized := make([]string, 0, len(dates))
	for _, date := range dates {
		serialized = append(serialized, taskdomain.NormalizeDate(date).Format(time.DateOnly))
	}

	return json.Marshal(serialized)
}

func unmarshalSpecificDates(raw []byte) ([]time.Time, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	var serialized []string
	if err := json.Unmarshal(raw, &serialized); err != nil {
		return nil, err
	}

	dates := make([]time.Time, 0, len(serialized))
	for _, value := range serialized {
		date, err := time.Parse(time.DateOnly, value)
		if err != nil {
			return nil, err
		}

		dates = append(dates, taskdomain.NormalizeDate(date))
	}

	return dates, nil
}
