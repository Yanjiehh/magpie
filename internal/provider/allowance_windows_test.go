package provider

import (
	"testing"
	"time"
)

func TestWindowsOfLastKeepAsideAndDropText(t *testing.T) {
	now := time.Now()
	runsOut := now.Add(4 * time.Hour)
	e := lastQuota{At: now, Q: SubscriptionQuota{Windows: []QuotaWindow{
		{Name: "Total", Used: 3.3, Amount: 751, Limit: 22700, Unit: "credits", RunsOut: 198, RunsOutAt: &runsOut},
		{Name: "Daily pool", Used: 58.5, Amount: 702, Limit: 1200, Unit: "credits", RunsOut: 198, RunsOutAt: &runsOut, Aside: true},
		{Name: "check-in", Text: true},
	}}}
	got := windowsOfLast(e)
	if len(got) != 2 {
		t.Fatalf("windows = %d, want 2 (aside kept, text dropped)", len(got))
	}
	if got[1].Name != "Daily pool" || !got[1].Aside || got[1].Limit != 1200 || got[1].Used != 58.5 {
		t.Fatalf("aside window = %+v, want the Daily pool's own numbers", got[1])
	}
	if !got[1].RunsOutAt.Equal(runsOut) || got[1].RunsOut != 198 {
		t.Fatalf("aside expiry = %v / %v, want %v / 198", got[1].RunsOutAt, got[1].RunsOut, runsOut)
	}
}

func TestExpiringOfIsAbsolutePerHour(t *testing.T) {
	now := time.Now()
	ws := []AllowanceWindow{
		{Name: "small stage", RunsOut: 40, RunsOutAt: now.Add(10 * time.Hour), Unit: "credits"},
		{Name: "big pool", RunsOut: 400, RunsOutAt: now.Add(100 * time.Hour), Unit: "credits"},
		{Name: "past", RunsOut: 999, RunsOutAt: now.Add(-time.Hour), Unit: "credits"},
	}
	got, unit := ExpiringOf(ws, now)
	if unit != "credits" {
		t.Fatalf("unit = %q, want credits", unit)
	}
	// 40 / 10 = 4 per hour, and 400 / 100 = 4 per hour: equal here, but
	// each is absolute, never diluted by the other window's total.
	if got != 4 {
		t.Fatalf("expiring = %v, want 4 per hour", got)
	}
}

func TestExpiringOfPicksTheFastestLoss(t *testing.T) {
	now := time.Now()
	ws := []AllowanceWindow{
		{Name: "slow", RunsOut: 10, RunsOutAt: now.Add(10 * time.Hour), Unit: "points"},
		{Name: "fast", RunsOut: 30, RunsOutAt: now.Add(20 * time.Hour), Unit: "points"},
	}
	got, _ := ExpiringOf(ws, now)
	if got != 1.5 {
		t.Fatalf("expiring = %v, want 1.5 (30 / 20)", got)
	}
}