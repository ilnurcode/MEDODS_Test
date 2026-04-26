package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	"example.com/taskservice/internal/recurrence"
)

type createTaskRequestDTO struct {
	Title         string                `json:"title"`
	Description   string                `json:"description"`
	Status        taskdomain.Status     `json:"status"`
	ScheduledDate *string               `json:"scheduled_date"`
	Recurrence    *recurrenceRequestDTO `json:"recurrence"`
}

type updateTaskRequestDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
}

type recurrenceRequestDTO struct {
	Type         string   `json:"type"`
	StartDate    *string  `json:"start_date"`
	EndDate      *string  `json:"end_date"`
	IntervalDays *int     `json:"interval_days"`
	DayOfMonth   *int     `json:"day_of_month"`
	Dates        []string `json:"dates"`
	Parity       *string  `json:"parity"`
}

type createRecurringTasksResponseDTO struct {
	RecurrenceGroupID string    `json:"recurrence_group_id"`
	CreatedCount      int       `json:"created_count"`
	Tasks             []taskDTO `json:"tasks"`
}

type taskDTO struct {
	ID                int64             `json:"id"`
	Title             string            `json:"title"`
	Description       string            `json:"description"`
	Status            taskdomain.Status `json:"status"`
	ScheduledDate     *string           `json:"scheduled_date"`
	RecurrenceGroupID *string           `json:"recurrence_group_id"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:                task.ID,
		Title:             task.Title,
		Description:       task.Description,
		Status:            task.Status,
		ScheduledDate:     formatDate(task.ScheduledDate),
		RecurrenceGroupID: task.RecurrenceGroupID,
		CreatedAt:         task.CreatedAt,
		UpdatedAt:         task.UpdatedAt,
	}
}

func formatDate(date *time.Time) *string {
	if date == nil {
		return nil
	}

	formatted := recurrence.FormatDate(*date)
	return &formatted
}
