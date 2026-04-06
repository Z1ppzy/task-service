package task

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
	UpsertRecurrence(ctx context.Context, taskID int64, rule *taskdomain.RecurrenceRule) error
	DeleteRecurrence(ctx context.Context, taskID int64) error
	ListRecurringTasks(ctx context.Context) ([]taskdomain.Task, error)
	CreateGeneratedIfNotExists(ctx context.Context, task *taskdomain.Task) error
	DeleteGeneratedFromDate(ctx context.Context, sourceTaskID int64, from time.Time) error
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
}

type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	DueDate     *time.Time
	Recurrence  *taskdomain.RecurrenceRule
}

type UpdateInput struct {
	Title         string
	Description   string
	Status        taskdomain.Status
	DueDate       *time.Time
	DueDateSet    bool
	Recurrence    *taskdomain.RecurrenceRule
	RecurrenceSet bool
}
