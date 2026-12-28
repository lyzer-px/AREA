// Package timeblock is the time block service: an Action that is due at regular times and a REAction that waits, with
// no account.
// See docs/services/timeblock.md.
package timeblock

import (
	"strings"
	"time"
	_ "time/tzdata" // the zones even in an image with no /usr/share/zoneinfo

	"github.com/lyzer-px/AREA/server/internal/catalog"
)

// The units of an interval. Minutes and hours are elapsed time; days, months and years keep the time of day
// in the time zone, across daylight saving changes.
var units = []string{"minutes", "hours", "days", "months", "years"}

// Service is the time block. It has no account.
type Service struct{}

// New returns the time block service.
func New() Service { return Service{} }

// ID is stored in workflows: never change it.
func (Service) ID() string                    { return "timeblock" }
func (Service) Name() string                  { return "Time block" }
func (Service) Description() string           { return "Starts a workflow at regular times, or makes it wait" }
func (Service) OAuth() *catalog.OAuthSettings { return nil }

// Reactions has one REAction, sleep.
func (Service) Reactions() []catalog.ReactionSpec {
	return []catalog.ReactionSpec{{
		ID:          "sleep",
		Name:        "Sleep",
		Description: "Waits N seconds, minutes, hours or days (7 days at most), then goes on",
		Fields: []catalog.FieldSpec{
			{Name: "value", Type: catalog.Integer, Required: true},
			{Name: "unit", Type: catalog.String, Required: true, Options: []string{"seconds", "minutes", "hours", "days"}},
		},
		Wait: Sleep,
	}}
}

// MaxSleep bounds a sleep: the runs that wait are in memory, and a workflow can start one every minute.
const MaxSleep = 7 * 24 * time.Hour

// Sleep reads the fields of a sleep node. A day is 24 hours. The error is a *catalog.FieldError.
func Sleep(fields catalog.Values) (time.Duration, error) {
	name, _ := fields["unit"].(string)
	unit := map[string]time.Duration{"seconds": time.Second, "minutes": time.Minute, "hours": time.Hour, "days": 24 * time.Hour}[name]
	v, ok := fields["value"].(int64)
	switch {
	case !ok:
		return 0, &catalog.FieldError{Field: "value", Reason: "not_an_integer"}
	case v < 1:
		return 0, &catalog.FieldError{Field: "value", Reason: "too_small"}
	case unit == 0:
		return 0, &catalog.FieldError{Field: "unit", Reason: "unknown_option"}
	case v > int64(MaxSleep/unit):
		return 0, &catalog.FieldError{Field: "value", Reason: "too_large"}
	}
	return time.Duration(v) * unit, nil
}

// Actions has one Action, every.
func (Service) Actions() []catalog.ActionSpec {
	return []catalog.ActionSpec{{
		ID:          "every",
		Name:        "Every",
		Description: "Every N minutes, hours, days, months or years, in a time zone",
		Detection:   catalog.Clock,
		Fields: []catalog.FieldSpec{
			{Name: "value", Type: catalog.Integer, Required: true},
			{Name: "unit", Type: catalog.String, Required: true, Options: units},
			{Name: "time_zone", Type: catalog.String}, // an IANA name, such as Europe/Paris; UTC when empty
		},
		Publishes: []catalog.KeySpec{
			{Key: "time", Type: catalog.String},    // RFC 3339 in the time zone
			{Key: "date", Type: catalog.String},    // YYYY-MM-DD in the time zone
			{Key: "weekday", Type: catalog.String}, // monday … sunday
		},
		Check: func(fields catalog.Values) error { _, err := Parse(fields); return err },
	}}
}

// MaxValue bounds the value, so that the due times stay within Go's time range: 999,999 years at most.
const MaxValue = 999_999

// Interval is the parsed fields of an every node.
type Interval struct {
	Value int
	Unit  string
	Zone  *time.Location
}

// Parse reads and checks the fields of an every node. The error is a *catalog.FieldError.
func Parse(fields catalog.Values) (Interval, error) {
	var iv Interval
	v, ok := fields["value"].(int64)
	switch {
	case !ok:
		return iv, &catalog.FieldError{Field: "value", Reason: "not_an_integer"}
	case v < 1:
		return iv, &catalog.FieldError{Field: "value", Reason: "too_small"}
	case v > MaxValue:
		return iv, &catalog.FieldError{Field: "value", Reason: "too_large"}
	}
	iv.Value = int(v)
	iv.Unit, _ = fields["unit"].(string)
	if !isUnit(iv.Unit) {
		return iv, &catalog.FieldError{Field: "unit", Reason: "unknown_option"}
	}
	name, _ := fields["time_zone"].(string)
	iv.Zone = time.UTC
	if name != "" {
		zone, err := time.LoadLocation(name)
		if err != nil || name == "Local" { // Local is the server's zone, not one the user chose
			return iv, &catalog.FieldError{Field: "time_zone", Reason: "unknown_time_zone"}
		}
		iv.Zone = zone
	}
	return iv, nil
}

func isUnit(u string) bool {
	for _, x := range units {
		if u == x {
			return true
		}
	}
	return false
}

// Next gives the first due time after `after`. The due times are anchor + k intervals, k ≥ 1, counted from the
// anchor so they never drift: monthly from 31 January is due on 28 February, then 31 March. A day that does not
// exist in a month is the month's last day. Due times missed while the server was down are skipped.
func (iv Interval) Next(anchor, after time.Time) time.Time {
	anchor = anchor.In(iv.Zone)
	k := max(iv.estimate(anchor, after), 1)
	for k > 1 && iv.due(anchor, k-1).After(after) {
		k--
	}
	for !iv.due(anchor, k).After(after) {
		k++
	}
	return iv.due(anchor, k)
}

// estimate is a k close to the first due time after `after`, so Next steps only a few times.
func (iv Interval) estimate(anchor, after time.Time) int {
	n := iv.Value
	switch iv.Unit {
	case "minutes":
		return int(after.Sub(anchor)/time.Minute) / n
	case "hours":
		return int(after.Sub(anchor)/time.Hour) / n
	case "days":
		return int(after.Sub(anchor)/(24*time.Hour)) / n
	}
	a := after.In(iv.Zone)
	months := (a.Year()-anchor.Year())*12 + int(a.Month()-anchor.Month())
	if iv.Unit == "years" {
		return months / 12 / n
	}
	return months / n
}

// due is the k-th due time after the anchor.
func (iv Interval) due(anchor time.Time, k int) time.Time {
	n := k * iv.Value
	switch iv.Unit {
	case "minutes":
		return anchor.Add(time.Duration(n) * time.Minute)
	case "hours":
		return anchor.Add(time.Duration(n) * time.Hour)
	case "days":
		return anchor.AddDate(0, 0, n)
	case "years":
		n *= 12
	}
	y, m, d := anchor.Date()
	first := time.Date(y, m+time.Month(n), 1, anchor.Hour(), anchor.Minute(), anchor.Second(), anchor.Nanosecond(), iv.Zone)
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(d, last)-1)
}

// Publishes gives the values an every node publishes for a due time.
func (iv Interval) Publishes(at time.Time) catalog.Values {
	at = at.In(iv.Zone)
	return catalog.Values{
		"time":    at.Format(time.RFC3339),
		"date":    at.Format(time.DateOnly),
		"weekday": strings.ToLower(at.Weekday().String()),
	}
}
