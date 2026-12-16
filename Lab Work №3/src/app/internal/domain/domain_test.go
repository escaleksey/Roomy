package domain

import (
	"testing"
	"time"
)

func TestRules(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	req := Request{Starts: now, Ends: now.Add(time.Hour), Resources: []int64{10}, Purpose: "Встреча"}
	l := Limits{DurationMinutes: 60, HorizonDays: 7, ActiveLimit: 1}
	policy := Policy{IntervalRule{}, QuotaRule{}}
	if err := policy.Check(req, l, now); err != nil {
		t.Fatal(err)
	}
	l.ActiveCount = 1
	if err := policy.Check(req, l, now); err != ErrLimit {
		t.Fatal(err)
	}
	req.Resources = []int64{10, 10}
	if err := req.Validate(); err != ErrInput {
		t.Fatal(err)
	}
	req.Ends = req.Starts
	if err := req.Validate(); err != ErrInput {
		t.Fatal(err)
	}
}
