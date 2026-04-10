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

func (s *Service) Create(ctx context.Context, input CreateInput) ([]taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()

	if normalized.Recurrence == nil {
		model := &taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		created, err := s.repo.Create(ctx, model)
		if err != nil {
			return nil, err
		}
		return []taskdomain.Task{*created}, nil
	}

	dates, err := generateDates(normalized.Recurrence)
	if err != nil {
		return nil, err
	}

	if len(dates) == 0 {
		return nil, fmt.Errorf("%w: no dates generated for given recurrence settings", ErrInvalidInput)
	}

	settings := &taskdomain.RecurrenceSettings{
		Type:          normalized.Recurrence.Type,
		Interval:      normalized.Recurrence.Interval,
		DayOfMonth:    normalized.Recurrence.DayOfMonth,
		SpecificDates: normalized.Recurrence.SpecificDates,
		Parity:        normalized.Recurrence.Parity,
		StartDate:     normalized.Recurrence.StartDate,
		EndDate:       normalized.Recurrence.EndDate,
	}

	recurrenceID, err := s.repo.CreateRecurrenceSettings(ctx, settings)
	if err != nil {
		return nil, err
	}

	tasks := make([]taskdomain.Task, 0, len(dates))
	for _, date := range dates {
		d := date
		model := &taskdomain.Task{
			Title:         normalized.Title,
			Description:   normalized.Description,
			Status:        normalized.Status,
			RecurrenceID:  &recurrenceID,
			ScheduledDate: &d,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		created, err := s.repo.Create(ctx, model)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *created)
	}

	return tasks, nil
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

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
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

	if input.Recurrence != nil {
		if err := validateRecurrenceInput(input.Recurrence); err != nil {
			return CreateInput{}, err
		}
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

	return input, nil
}

func validateRecurrenceInput(r *RecurrenceInput) error {
	if !r.Type.Valid() {
		return fmt.Errorf("%w: invalid recurrence type '%s'", ErrInvalidInput, r.Type)
	}

	switch r.Type {
	case taskdomain.RecurrenceDaily:
		if r.Interval == nil || *r.Interval <= 0 {
			return fmt.Errorf("%w: interval must be positive for daily recurrence", ErrInvalidInput)
		}
		if r.StartDate == nil || r.EndDate == nil {
			return fmt.Errorf("%w: start_date and end_date are required for daily recurrence", ErrInvalidInput)
		}
		if !r.EndDate.After(*r.StartDate) {
			return fmt.Errorf("%w: end_date must be after start_date", ErrInvalidInput)
		}

	case taskdomain.RecurrenceMonthly:
		if r.DayOfMonth == nil || *r.DayOfMonth < 1 || *r.DayOfMonth > 30 {
			return fmt.Errorf("%w: day_of_month must be between 1 and 30 for monthly recurrence", ErrInvalidInput)
		}
		if r.StartDate == nil || r.EndDate == nil {
			return fmt.Errorf("%w: start_date and end_date are required for monthly recurrence", ErrInvalidInput)
		}
		if r.EndDate.Before(*r.StartDate) {
			return fmt.Errorf("%w: end_date must be after or equal to start_date", ErrInvalidInput)
		}

	case taskdomain.RecurrenceSpecificDates:
		if len(r.SpecificDates) == 0 {
			return fmt.Errorf("%w: specific_dates cannot be empty", ErrInvalidInput)
		}

	case taskdomain.RecurrenceParity:
		if r.Parity == nil || !r.Parity.Valid() {
			return fmt.Errorf("%w: parity must be 'even' or 'odd'", ErrInvalidInput)
		}
		if r.StartDate == nil || r.EndDate == nil {
			return fmt.Errorf("%w: start_date and end_date are required for parity recurrence", ErrInvalidInput)
		}
		if !r.EndDate.After(*r.StartDate) {
			return fmt.Errorf("%w: end_date must be after start_date", ErrInvalidInput)
		}
	}

	return nil
}

func generateDates(r *RecurrenceInput) ([]time.Time, error) {
	switch r.Type {
	case taskdomain.RecurrenceDaily:
		var dates []time.Time
		for d := truncateToDate(*r.StartDate); !d.After(truncateToDate(*r.EndDate)); d = d.AddDate(0, 0, *r.Interval) {
			dates = append(dates, d)
		}
		return dates, nil

	case taskdomain.RecurrenceMonthly:
		var dates []time.Time
		startYear, startMonth, _ := r.StartDate.Date()
		endYear, endMonth, _ := r.EndDate.Date()

		y, m := startYear, startMonth
		for y < endYear || (y == endYear && m <= endMonth) {
			day := *r.DayOfMonth
			lastDay := daysInMonth(y, m)
			if day > lastDay {
				day = lastDay
			}
			d := time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
			if !d.Before(truncateToDate(*r.StartDate)) && !d.After(truncateToDate(*r.EndDate)) {
				dates = append(dates, d)
			}
			m++
			if m > 12 {
				m = 1
				y++
			}
		}
		return dates, nil

	case taskdomain.RecurrenceSpecificDates:
		dates := make([]time.Time, 0, len(r.SpecificDates))
		for _, d := range r.SpecificDates {
			dates = append(dates, truncateToDate(d))
		}
		return dates, nil

	case taskdomain.RecurrenceParity:
		var dates []time.Time
		for d := truncateToDate(*r.StartDate); !d.After(truncateToDate(*r.EndDate)); d = d.AddDate(0, 0, 1) {
			day := d.Day()
			isEven := day%2 == 0
			if (*r.Parity == taskdomain.ParityEven && isEven) ||
				(*r.Parity == taskdomain.ParityOdd && !isEven) {
				dates = append(dates, d)
			}
		}
		return dates, nil

	default:
		return nil, fmt.Errorf("%w: unsupported recurrence type", ErrInvalidInput)
	}
}

func truncateToDate(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func daysInMonth(y int, m time.Month) int {
	return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
