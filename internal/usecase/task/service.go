package task

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	"example.com/taskservice/internal/recurrence"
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

	model := &taskdomain.Task{
		Title:         normalized.Title,
		Description:   normalized.Description,
		Status:        normalized.Status,
		ScheduledDate: normalized.ScheduledDate,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) CreateWithRecurrence(ctx context.Context, input CreateWithRecurrenceInput) (*CreateWithRecurrenceOutput, error) {
	base, err := validateCreateFields(input.Title, input.Description, input.Status)
	if err != nil {
		return nil, err
	}

	rule, dates, err := validateRecurrenceInput(input.Recurrence)
	if err != nil {
		return nil, err
	}
	if len(dates) == 0 {
		return nil, fmt.Errorf("%w: recurrence produced no scheduled dates", ErrInvalidInput)
	}

	groupID, err := newRecurrenceGroupID()
	if err != nil {
		return nil, err
	}

	now := s.now()
	groupIDValue := groupID
	models := make([]taskdomain.Task, 0, len(dates))
	for _, date := range dates {
		scheduledDate := date
		models = append(models, taskdomain.Task{
			Title:             base.Title,
			Description:       base.Description,
			Status:            base.Status,
			ScheduledDate:     &scheduledDate,
			RecurrenceGroupID: &groupIDValue,
			CreatedAt:         now,
			UpdatedAt:         now,
		})
	}

	domainRule := recurrenceRuleToDomain(groupID, rule, dates, now)
	created, err := s.repo.CreateWithRecurrence(ctx, domainRule, models)
	if err != nil {
		return nil, err
	}

	return &CreateWithRecurrenceOutput{
		RecurrenceGroupID: groupID,
		Tasks:             created,
	}, nil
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

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context, input ListInput) ([]taskdomain.Task, error) {
	filter, err := validateListInput(input)
	if err != nil {
		return nil, err
	}

	return s.repo.List(ctx, filter)
}

type validatedCreateInput struct {
	Title         string
	Description   string
	Status        taskdomain.Status
	ScheduledDate *time.Time
}

func validateCreateInput(input CreateInput) (validatedCreateInput, error) {
	base, err := validateCreateFields(input.Title, input.Description, input.Status)
	if err != nil {
		return validatedCreateInput{}, err
	}

	scheduledDate, err := parseOptionalDate(input.ScheduledDate, "scheduled_date")
	if err != nil {
		return validatedCreateInput{}, err
	}

	return validatedCreateInput{
		Title:         base.Title,
		Description:   base.Description,
		Status:        base.Status,
		ScheduledDate: scheduledDate,
	}, nil
}

func validateCreateFields(title string, description string, status taskdomain.Status) (validatedCreateInput, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)

	if title == "" {
		return validatedCreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if status == "" {
		status = taskdomain.StatusNew
	}

	if !status.Valid() {
		return validatedCreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return validatedCreateInput{
		Title:       title,
		Description: description,
		Status:      status,
	}, nil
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

	return input, nil
}

func validateRecurrenceInput(input RecurrenceInput) (recurrence.Rule, []time.Time, error) {
	rule := recurrence.Rule{
		Type: strings.TrimSpace(input.Type),
	}

	switch rule.Type {
	case recurrence.TypeDaily:
		startDate, endDate, err := parseRequiredRange(input.StartDate, input.EndDate)
		if err != nil {
			return recurrence.Rule{}, nil, err
		}
		if input.IntervalDays == nil {
			return recurrence.Rule{}, nil, fmt.Errorf("%w: interval_days is required", ErrInvalidInput)
		}

		rule.StartDate = startDate
		rule.EndDate = endDate
		rule.IntervalDays = *input.IntervalDays

	case recurrence.TypeMonthly:
		startDate, endDate, err := parseRequiredRange(input.StartDate, input.EndDate)
		if err != nil {
			return recurrence.Rule{}, nil, err
		}
		if input.DayOfMonth == nil {
			return recurrence.Rule{}, nil, fmt.Errorf("%w: day_of_month is required", ErrInvalidInput)
		}

		rule.StartDate = startDate
		rule.EndDate = endDate
		rule.DayOfMonth = *input.DayOfMonth

	case recurrence.TypeSpecificDates:
		if len(input.Dates) == 0 {
			return recurrence.Rule{}, nil, fmt.Errorf("%w: dates must contain at least one date", ErrInvalidInput)
		}

		dates := make([]time.Time, 0, len(input.Dates))
		for _, rawDate := range input.Dates {
			parsed, err := parseRequiredDate(rawDate, "dates")
			if err != nil {
				return recurrence.Rule{}, nil, err
			}
			dates = append(dates, parsed)
		}
		rule.Dates = dates

	case recurrence.TypeMonthParity:
		startDate, endDate, err := parseRequiredRange(input.StartDate, input.EndDate)
		if err != nil {
			return recurrence.Rule{}, nil, err
		}
		if input.Parity == nil || strings.TrimSpace(*input.Parity) == "" {
			return recurrence.Rule{}, nil, fmt.Errorf("%w: parity is required", ErrInvalidInput)
		}

		rule.StartDate = startDate
		rule.EndDate = endDate
		rule.Parity = strings.TrimSpace(*input.Parity)

	default:
		return recurrence.Rule{}, nil, fmt.Errorf("%w: unsupported recurrence type", ErrInvalidInput)
	}

	dates, err := recurrence.GenerateDates(rule, recurrence.DefaultMaxTasks)
	if err != nil {
		return recurrence.Rule{}, nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	return rule, dates, nil
}

func validateListInput(input ListInput) (taskdomain.ListFilter, error) {
	var filter taskdomain.ListFilter

	dateFrom, err := parseOptionalDate(input.DateFrom, "date_from")
	if err != nil {
		return taskdomain.ListFilter{}, err
	}
	dateTo, err := parseOptionalDate(input.DateTo, "date_to")
	if err != nil {
		return taskdomain.ListFilter{}, err
	}
	if dateFrom != nil && dateTo != nil && dateFrom.After(*dateTo) {
		return taskdomain.ListFilter{}, fmt.Errorf("%w: date_from must be less than or equal to date_to", ErrInvalidInput)
	}

	filter.DateFrom = dateFrom
	filter.DateTo = dateTo

	if input.RecurrenceGroupID != nil {
		recurrenceGroupID := strings.TrimSpace(*input.RecurrenceGroupID)
		if recurrenceGroupID == "" {
			return taskdomain.ListFilter{}, fmt.Errorf("%w: recurrence_group_id must not be empty", ErrInvalidInput)
		}
		filter.RecurrenceGroupID = &recurrenceGroupID
	}

	return filter, nil
}

func parseRequiredRange(rawStartDate *string, rawEndDate *string) (time.Time, time.Time, error) {
	if rawStartDate == nil || strings.TrimSpace(*rawStartDate) == "" {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: start_date is required", ErrInvalidInput)
	}
	if rawEndDate == nil || strings.TrimSpace(*rawEndDate) == "" {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: end_date is required", ErrInvalidInput)
	}

	startDate, err := parseRequiredDate(*rawStartDate, "start_date")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	endDate, err := parseRequiredDate(*rawEndDate, "end_date")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	if startDate.After(endDate) {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: start_date must be less than or equal to end_date", ErrInvalidInput)
	}

	return startDate, endDate, nil
}

func parseOptionalDate(rawDate *string, field string) (*time.Time, error) {
	if rawDate == nil {
		return nil, nil
	}

	parsed, err := parseRequiredDate(*rawDate, field)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func parseRequiredDate(rawDate string, field string) (time.Time, error) {
	rawDate = strings.TrimSpace(rawDate)
	if rawDate == "" {
		return time.Time{}, fmt.Errorf("%w: %s must be in YYYY-MM-DD format", ErrInvalidInput, field)
	}

	parsed, err := recurrence.ParseDate(rawDate)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %s must be in YYYY-MM-DD format", ErrInvalidInput, field)
	}

	return parsed, nil
}

func recurrenceRuleToDomain(groupID string, rule recurrence.Rule, dates []time.Time, createdAt time.Time) *taskdomain.RecurrenceRule {
	domainRule := &taskdomain.RecurrenceRule{
		GroupID:   groupID,
		Type:      rule.Type,
		CreatedAt: createdAt,
	}

	if !rule.StartDate.IsZero() {
		startDate := rule.StartDate
		domainRule.StartDate = &startDate
	}
	if !rule.EndDate.IsZero() {
		endDate := rule.EndDate
		domainRule.EndDate = &endDate
	}
	if rule.IntervalDays > 0 {
		intervalDays := rule.IntervalDays
		domainRule.IntervalDays = &intervalDays
	}
	if rule.DayOfMonth > 0 {
		dayOfMonth := rule.DayOfMonth
		domainRule.DayOfMonth = &dayOfMonth
	}
	if rule.Parity != "" {
		parity := rule.Parity
		domainRule.Parity = &parity
	}
	if rule.Type == recurrence.TypeSpecificDates {
		domainRule.SpecificDates = append([]time.Time(nil), dates...)
	}

	return domainRule
}

func newRecurrenceGroupID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes[:]), nil
}
