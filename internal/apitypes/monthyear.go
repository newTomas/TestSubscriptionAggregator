package apitypes

import (
	"encoding/json"
	"fmt"
	"time"
)

const monthYearLayout = "01-2006"

type MonthYear time.Time

func NewMonthYear(t time.Time) MonthYear { return MonthYear(t) }

func NewMonthYearPtr(t *time.Time) *MonthYear {
	if t == nil {
		return nil
	}
	m := MonthYear(*t)
	return &m
}

func (m *MonthYear) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := ParseMonthYear(s)
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}

func (m MonthYear) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(m).Format(monthYearLayout))
}

func (m MonthYear) Time() time.Time { return time.Time(m) }

func (m *MonthYear) TimePtr() *time.Time {
	if m == nil {
		return nil
	}
	t := time.Time(*m)
	return &t
}

func ParseMonthYear(s string) (MonthYear, error) {
	t, err := time.Parse(monthYearLayout, s)
	if err != nil {
		return MonthYear{}, fmt.Errorf("must be in MM-YYYY format: %w", err)
	}
	return MonthYear(t), nil
}

func (m MonthYear) String() string { return time.Time(m).Format(monthYearLayout) }
