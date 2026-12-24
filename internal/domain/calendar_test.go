package domain

import (
	"testing"
	"time"
)

func TestCalendar(t *testing.T) {
	now := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	a := CalendarItem{ID: 1, Number: 1, Date: "2027-01-09", Timezone: "Europe/Moscow"}
	b := CalendarItem{ID: 2, Number: 2, Date: "2027-01-23", Timezone: "Europe/Moscow"}
	for _, tt := range []struct {
		name  string
		dates map[int64]string
		bad   bool
	}{
		{"swap", map[int64]string{1: b.Date, 2: a.Date}, false},
		{"missing", map[int64]string{1: b.Date}, true},
		{"collision", map[int64]string{1: b.Date, 2: b.Date}, true},
		{"past", map[int64]string{1: "2026-12-01", 2: b.Date}, true},
		{"unknown", map[int64]string{1: a.Date, 3: b.Date}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rows, err := PlanCalendar([]CalendarItem{a, b}, tt.dates, now, 168*time.Hour)
			if (err != nil) != tt.bad {
				t.Fatalf("unexpected error %v", err)
			}
			if !tt.bad && (rows[0].ID != 2 || rows[0].Number != 1 || rows[0].Status != "registration_closed" || rows[1].Status != "upcoming" || rows[1].Closes.UTC().Hour() != 6) {
				t.Fatal(rows)
			}
		})
	}
	a.Status = "completed"
	if _, err := PlanCalendar([]CalendarItem{a, b}, map[int64]string{1: b.Date, 2: a.Date}, now, 0); err == nil {
		t.Fatal("moved completed stage")
	}
}
