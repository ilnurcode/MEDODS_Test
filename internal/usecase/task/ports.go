package task

import (
	"context"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	CreateWithRecurrence(ctx context.Context, rule *taskdomain.RecurrenceRule, tasks []taskdomain.Task) ([]taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter taskdomain.ListFilter) ([]taskdomain.Task, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	CreateWithRecurrence(ctx context.Context, input CreateWithRecurrenceInput) (*CreateWithRecurrenceOutput, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, input ListInput) ([]taskdomain.Task, error)
}

type CreateInput struct {
	Title         string
	Description   string
	Status        taskdomain.Status
	ScheduledDate *string
}

type CreateWithRecurrenceInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	Recurrence  RecurrenceInput
}

type RecurrenceInput struct {
	Type         string
	StartDate    *string
	EndDate      *string
	IntervalDays *int
	DayOfMonth   *int
	Dates        []string
	Parity       *string
}

type CreateWithRecurrenceOutput struct {
	RecurrenceGroupID string
	Tasks             []taskdomain.Task
}

type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
}

type ListInput struct {
	DateFrom          *string
	DateTo            *string
	RecurrenceGroupID *string
}
