package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInput  = errors.New("проверьте интервал, цель и состав заявки")
	ErrAuth   = errors.New("неверный токен участника")
	ErrAccess = errors.New("нет доступа к выбранному ресурсу или проекту")
	ErrPeriod = errors.New("интервал вне правил проекта")
	ErrLimit  = errors.New("достигнут лимит активных заявок")
	ErrState  = errors.New("выбранный ресурс недоступен")
	ErrBusy   = errors.New("ресурс или его помещение уже заняты")
)

type Author struct {
	Session []byte
	Email   string
}

type Request struct {
	Starts    time.Time `json:"starts_at"`
	Ends      time.Time `json:"ends_at"`
	Resources []int64   `json:"resources"`
	Purpose   string    `json:"purpose"`
	Email     string    `json:"email,omitempty"`
}

func (r Request) Validate() error {
	if r.Starts.IsZero() || !r.Ends.After(r.Starts) || strings.TrimSpace(r.Purpose) == "" || len(r.Resources) == 0 {
		return ErrInput
	}
	seen := make(map[int64]bool, len(r.Resources))
	for _, id := range r.Resources {
		if id <= 0 || seen[id] {
			return ErrInput
		}
		seen[id] = true
	}
	return nil
}

type Limits struct{ DurationMinutes, HorizonDays, ActiveLimit, ActiveCount int }
type Rule interface {
	Check(Request, Limits, time.Time) error
}
type IntervalRule struct{}

func (IntervalRule) Check(r Request, l Limits, now time.Time) error {
	if r.Starts.Before(now) || r.Starts.After(now.AddDate(0, 0, l.HorizonDays)) || r.Ends.Sub(r.Starts) > time.Duration(l.DurationMinutes)*time.Minute {
		return ErrPeriod
	}
	return nil
}

type QuotaRule struct{}

func (QuotaRule) Check(_ Request, l Limits, _ time.Time) error {
	if l.ActiveCount >= l.ActiveLimit {
		return ErrLimit
	}
	return nil
}

type Policy []Rule

func (p Policy) Check(r Request, l Limits, now time.Time) error {
	for _, rule := range p {
		if err := rule.Check(r, l, now); err != nil {
			return err
		}
	}
	return nil
}
