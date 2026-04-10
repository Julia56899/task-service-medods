package task

import "time"

type RecurrenceType string

const (
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthly       RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceParity        RecurrenceType = "parity"
)

type Parity string

const (
	ParityEven Parity = "even"
	ParityOdd  Parity = "odd"
)

func (t RecurrenceType) Valid() bool {
	switch t {
	case RecurrenceDaily, RecurrenceMonthly, RecurrenceSpecificDates, RecurrenceParity:
		return true
	default:
		return false
	}
}

func (p Parity) Valid() bool {
	return p == ParityEven || p == ParityOdd
}

type RecurrenceSettings struct {
	ID            int64
	Type          RecurrenceType
	Interval      *int
	DayOfMonth    *int
	SpecificDates []time.Time
	Parity        *Parity
	StartDate     *time.Time
	EndDate       *time.Time
}
