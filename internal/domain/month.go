package domain

import (
	"fmt"
	"time"
)

const MonthYearLayout = "01-2006"

func ParseMonthYear(s string) (time.Time, error) {
	t, err := time.Parse(MonthYearLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid month-year format, expected MM-YYYY: %w", err)
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

func FormatMonthYear(t time.Time) string {
	return t.In(time.UTC).Format(MonthYearLayout)
}
