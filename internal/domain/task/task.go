package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID                int64      `json:"id"`
	Title             string     `json:"title"`
	Description       string     `json:"description"`
	Status            Status     `json:"status"`
	ScheduledDate     *time.Time `json:"scheduled_date"`
	RecurrenceGroupID *string    `json:"recurrence_group_id"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type RecurrenceRule struct {
	GroupID       string
	Type          string
	StartDate     *time.Time
	EndDate       *time.Time
	IntervalDays  *int
	DayOfMonth    *int
	Parity        *string
	SpecificDates []time.Time
	CreatedAt     time.Time
}

type ListFilter struct {
	DateFrom          *time.Time
	DateTo            *time.Time
	RecurrenceGroupID *string
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
