package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrServiceNameEmpty  = errors.New("service_name is required")
	ErrPriceInvalid      = errors.New("price must be a non-negative integer")
	ErrStartDateRequired = errors.New("start_date is required")
	ErrEndBeforeStart    = errors.New("end_date must be >= start_date")
)

func ValidateSubscriptionFields(serviceName string, price int, start time.Time, end *time.Time) error {
	if strings.TrimSpace(serviceName) == "" {
		return ErrServiceNameEmpty
	}
	if price < 0 {
		return ErrPriceInvalid
	}
	if start.IsZero() {
		return ErrStartDateRequired
	}
	if end != nil && end.Before(start) {
		return ErrEndBeforeStart
	}
	return nil
}
