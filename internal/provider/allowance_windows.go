package provider

import (
	"strings"
	"time"
)

// AllowanceWindow is one window of an account's last good reading, aside
// windows included: what a strategy weighs a stage by. It is the same
// QuotaWindow the Usage page shows, with the fields routing needs and the
// json tags left off.
type AllowanceWindow struct {
	Name      string
	Used      float64
	Amount    float64
	Limit     float64
	Unit      string
	ResetsAt  time.Time
	RunsOutAt time.Time
	RunsOut   float64
	Outlasts  float64
	Aside     bool
	Credits   bool
	Model     string
}

// applies is whether the window counts model; "" counts every window.
func (w AllowanceWindow) applies(model string) bool {
	if model == "" {
		return true
	}
	model = strings.ToLower(model)
	return w.Model == "" || strings.Contains(model, strings.ToLower(w.Model))
}

// SeatWindows is the windows of the account a seat's key names:
// "<provider>@<user>" for an account or "<provider>#<user>" (a test's
// shape), nil for a key that reads no windows. Every window is returned;
// the caller filters by the model if it knows one.
//
// It reads the last good reading kept on disk (quotas.json), never the
// vendor: a strategy runs on the request's path and must not wait.
func SeatWindows(key string) []AllowanceWindow {
	pid, user, ok := strings.Cut(key, "@")
	if !ok {
		pid, user, ok = strings.Cut(key, "#")
	}
	if !ok || pid == "" || user == "" {
		return nil
	}
	c := &lastQuotas
	c.Lock()
	c.load()
	e, ok := c.m[pid+"/"+strings.ToLower(user)]
	c.Unlock()
	if !ok {
		return nil
	}
	return windowsOfLast(e)
}

// windowsOfLast is e's windows, text rows left out and the span/model the
// json leaves out taken from e.Spans.
func windowsOfLast(e lastQuota) []AllowanceWindow {
	out := make([]AllowanceWindow, 0, len(e.Q.Windows))
	for i, w := range e.Q.Windows {
		if w.Text {
			continue
		}
		aw := AllowanceWindow{Name: w.Name, Used: w.Used, Amount: w.Amount, Limit: w.Limit, Unit: w.Unit,
			RunsOut: w.RunsOut, Outlasts: w.Outlasts, Aside: w.Aside, Credits: w.Credits}
		if i < len(e.Spans) {
			aw.Model = e.Spans[i].Model
			aw.Aside = aw.Aside || e.Spans[i].Aside
		}
		aw.ResetsAt = resetOf(w, e.At)
		if w.RunsOutAt != nil {
			aw.RunsOutAt = *w.RunsOutAt
		}
		out = append(out, aw)
	}
	return out
}

// ExpiringOf is the most of what ws lose per hour until they run out, in
// the unit of that window: absolute, not a share, so a stage window and a
// week are comparable in the same unit. Zero when no window says when what
// it has left is lost.
func ExpiringOf(ws []AllowanceWindow, now time.Time) (float64, string) {
	var best float64
	var unit string
	for _, w := range ws {
		if w.RunsOut <= 0 || !w.RunsOutAt.After(now) {
			continue
		}
		hours := w.RunsOutAt.Sub(now).Hours()
		if hours < 1 {
			hours = 1
		}
		if rate := w.RunsOut / hours; rate > best {
			best, unit = rate, w.Unit
		}
	}
	return best, unit
}