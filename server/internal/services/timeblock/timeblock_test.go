package timeblock

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/lyzer-px/AREA/server/internal/catalog"
)

func at(t *testing.T, zone, value string) time.Time {
	t.Helper()
	loc, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	v, err := time.ParseInLocation("2006-01-02 15:04", value, loc)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// Case 4: the due times.
func TestNext(t *testing.T) {
	tests := []struct {
		name          string
		value         int64
		unit, zone    string
		anchor, after string
		want          []string // the next due times, each found from the one before
	}{
		{"5 minutes after 10:02", 5, "minutes", "", "2027-01-04 10:02", "2027-01-04 10:02", []string{"2027-01-04 10:07", "2027-01-04 10:12"}},
		{"a time between two due times", 5, "minutes", "", "2027-01-04 10:02", "2027-01-04 11:00", []string{"2027-01-04 11:02"}},
		{"after a long stop, the missed times are skipped", 1, "hours", "", "2027-01-04 10:30", "2027-03-01 08:00", []string{"2027-03-01 08:30"}},
		{"31 January, monthly: end of February, then 31 March", 1, "months", "", "2027-01-31 09:00", "2027-01-31 09:00", []string{"2027-02-28 09:00", "2027-03-31 09:00", "2027-04-30 09:00"}},
		{"29 February, yearly: 28 February, then 29 February again", 1, "years", "", "2028-02-29 09:00", "2028-02-29 09:00", []string{"2029-02-28 09:00", "2030-02-28 09:00", "2031-02-28 09:00", "2032-02-29 09:00"}},
		{"daily in Paris keeps 09:00 across the DST change", 1, "days", "Europe/Paris", "2027-03-27 09:00", "2027-03-27 09:00", []string{"2027-03-28 09:00", "2027-03-29 09:00"}},
		{"daily at 02:30 in Paris: 03:30 on the day it does not exist, then 02:30 again", 1, "days", "Europe/Paris", "2027-03-27 02:30", "2027-03-27 02:30", []string{"2027-03-28 03:30", "2027-03-29 02:30"}},
		{"hourly in Paris stays 60 minutes apart across the DST change", 1, "hours", "Europe/Paris", "2027-03-28 01:00", "2027-03-28 01:00", []string{"2027-03-28 03:00", "2027-03-28 04:00"}},
		{"every 3 days, far from the anchor", 3, "days", "", "2027-01-01 00:00", "2027-12-31 12:00", []string{"2028-01-02 00:00"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			zone := tc.zone
			if zone == "" {
				zone = "UTC"
			}
			iv, err := Parse(catalog.Values{"value": tc.value, "unit": tc.unit, "time_zone": tc.zone})
			if err != nil {
				t.Fatal(err)
			}
			anchor, after := at(t, zone, tc.anchor), at(t, zone, tc.after)
			for _, w := range tc.want {
				got := iv.Next(anchor, after)
				if want := at(t, zone, w); !got.Equal(want) {
					t.Fatalf("Next(%s) = %s, want %s", after, got, want)
				}
				after = got
			}
		})
	}
}

// Case 4: the fields the time block refuses.
func TestParseRefuses(t *testing.T) {
	tests := []struct {
		name   string
		fields catalog.Values
		field  string
		reason string
	}{
		{"value 0", catalog.Values{"value": int64(0), "unit": "days"}, "value", "too_small"},
		{"value too large", catalog.Values{"value": int64(MaxValue + 1), "unit": "days"}, "value", "too_large"},
		{"value not an integer", catalog.Values{"value": "5", "unit": "days"}, "value", "not_an_integer"},
		{"no value", catalog.Values{"unit": "days"}, "value", "not_an_integer"},
		{"unit weeks", catalog.Values{"value": int64(1), "unit": "weeks"}, "unit", "unknown_option"},
		{"zone Mars/Base", catalog.Values{"value": int64(1), "unit": "days", "time_zone": "Mars/Base"}, "time_zone", "unknown_time_zone"},
		{"zone Local", catalog.Values{"value": int64(1), "unit": "days", "time_zone": "Local"}, "time_zone", "unknown_time_zone"},
		{"zone a path", catalog.Values{"value": int64(1), "unit": "days", "time_zone": "../../etc/passwd"}, "time_zone", "unknown_time_zone"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(tc.fields)
			var fe *catalog.FieldError
			if !errors.As(err, &fe) || fe.Field != tc.field || fe.Reason != tc.reason {
				t.Fatalf("Parse() error = %v, want %s: %s", err, tc.field, tc.reason)
			}
		})
	}
}

func TestPublishes(t *testing.T) {
	iv, err := Parse(catalog.Values{"value": int64(1), "unit": "days", "time_zone": "Europe/Paris"})
	if err != nil {
		t.Fatal(err)
	}
	got := iv.Publishes(time.Date(2027, 1, 2, 23, 30, 0, 0, time.UTC)) // already Sunday in Paris
	want := catalog.Values{"time": "2027-01-03T00:30:00+01:00", "date": "2027-01-03", "weekday": "sunday"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %v, want %v", k, got[k], v)
		}
	}
}

func TestSleep(t *testing.T) {
	tests := []struct {
		value         any
		unit          string
		want          time.Duration
		field, reason string
	}{
		{int64(10), "seconds", 10 * time.Second, "", ""},
		{int64(5), "minutes", 5 * time.Minute, "", ""},
		{int64(2), "hours", 2 * time.Hour, "", ""},
		{int64(7), "days", MaxSleep, "", ""},
		{int64(8), "days", 0, "value", "too_large"},
		{int64(math.MaxInt64), "seconds", 0, "value", "too_large"}, // does not overflow
		{int64(0), "seconds", 0, "value", "too_small"},
		{int64(-1), "days", 0, "value", "too_small"},
		{"5", "days", 0, "value", "not_an_integer"},
		{int64(1), "months", 0, "unit", "unknown_option"},
		{int64(1), "", 0, "unit", "unknown_option"},
	}
	for _, tc := range tests {
		got, err := Sleep(catalog.Values{"value": tc.value, "unit": tc.unit})
		var fe *catalog.FieldError
		if tc.reason == "" && (err != nil || got != tc.want) ||
			tc.reason != "" && (!errors.As(err, &fe) || fe.Field != tc.field || fe.Reason != tc.reason) {
			t.Errorf("Sleep(%v %s) = %v, %v", tc.value, tc.unit, got, err)
		}
	}
	// The options offered are exactly the units Sleep reads.
	for _, u := range New().Reactions()[0].Fields[1].Options {
		if _, err := Sleep(catalog.Values{"value": int64(1), "unit": u}); err != nil {
			t.Errorf("unit %s: %v", u, err)
		}
	}
}
