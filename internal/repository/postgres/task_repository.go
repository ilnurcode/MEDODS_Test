package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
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
		INSERT INTO tasks (title, description, status, scheduled_date, recurrence_group_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, title, description, status, scheduled_date, recurrence_group_id, created_at, updated_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		nullableDate(task.ScheduledDate),
		nullableText(task.RecurrenceGroupID),
		task.CreatedAt,
		task.UpdatedAt,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) CreateWithRecurrence(ctx context.Context, rule *taskdomain.RecurrenceRule, tasks []taskdomain.Task) ([]taskdomain.Task, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	const insertRuleQuery = `
		INSERT INTO recurrence_rules (
			group_id,
			type,
			start_date,
			end_date,
			interval_days,
			day_of_month,
			parity,
			specific_dates,
			created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9)
	`

	if _, err := tx.Exec(
		ctx,
		insertRuleQuery,
		rule.GroupID,
		rule.Type,
		nullableDate(rule.StartDate),
		nullableDate(rule.EndDate),
		nullableInt(rule.IntervalDays),
		nullableInt(rule.DayOfMonth),
		nullableText(rule.Parity),
		specificDatesJSON(rule.SpecificDates),
		rule.CreatedAt,
	); err != nil {
		return nil, err
	}

	const insertTaskQuery = `
		INSERT INTO tasks (title, description, status, scheduled_date, recurrence_group_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, title, description, status, scheduled_date, recurrence_group_id, created_at, updated_at
	`

	created := make([]taskdomain.Task, 0, len(tasks))
	for i := range tasks {
		row := tx.QueryRow(
			ctx,
			insertTaskQuery,
			tasks[i].Title,
			tasks[i].Description,
			tasks[i].Status,
			nullableDate(tasks[i].ScheduledDate),
			nullableText(tasks[i].RecurrenceGroupID),
			tasks[i].CreatedAt,
			tasks[i].UpdatedAt,
		)

		task, err := scanTask(row)
		if err != nil {
			return nil, err
		}
		created = append(created, *task)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_date, recurrence_group_id, created_at, updated_at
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

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			updated_at = $4
		WHERE id = $5
		RETURNING id, title, description, status, scheduled_date, recurrence_group_id, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.UpdatedAt, task.ID)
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

func (r *Repository) List(ctx context.Context, filter taskdomain.ListFilter) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_date, recurrence_group_id, created_at, updated_at
		FROM tasks
		WHERE ($1::date IS NULL OR scheduled_date >= $1)
			AND ($2::date IS NULL OR scheduled_date <= $2)
			AND ($3::text IS NULL OR recurrence_group_id = $3)
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		nullableDate(filter.DateFrom),
		nullableDate(filter.DateTo),
		nullableText(filter.RecurrenceGroupID),
	)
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

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task              taskdomain.Task
		status            string
		scheduledDate     pgtype.Date
		recurrenceGroupID pgtype.Text
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&scheduledDate,
		&recurrenceGroupID,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	if scheduledDate.Valid {
		date := dateOnly(scheduledDate.Time)
		task.ScheduledDate = &date
	}
	if recurrenceGroupID.Valid {
		groupID := recurrenceGroupID.String
		task.RecurrenceGroupID = &groupID
	}

	return &task, nil
}

func nullableDate(value *time.Time) any {
	if value == nil {
		return nil
	}

	date := dateOnly(*value)
	return date
}

func nullableText(value *string) any {
	if value == nil {
		return nil
	}

	return *value
}

func nullableInt(value *int) any {
	if value == nil {
		return nil
	}

	return *value
}

func specificDatesJSON(dates []time.Time) any {
	if len(dates) == 0 {
		return nil
	}

	values := make([]string, 0, len(dates))
	for _, date := range dates {
		values = append(values, dateOnly(date).Format("2006-01-02"))
	}

	payload, err := json.Marshal(values)
	if err != nil {
		return nil
	}

	return string(payload)
}

func dateOnly(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
