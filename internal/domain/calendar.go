package domain

import (
	"errors"
	"sort"
	"time"
)

type CalendarItem struct {
	SeasonID int64      `json:"season_id"`
	Updated  *time.Time `json:"activity_updated_at,omitempty"`
	ID       int64      `json:"id"`
	Number   int        `json:"stage_number"`
	Date     string     `json:"stage_date"`
	Timezone string     `json:"timezone"`
	Code     string     `json:"event_code"`
	Name     string     `json:"event_name"`
	Status   string     `json:"status"`
	Closes   time.Time  `json:"registration_closes_at"`
	Count    int        `json:"registrations"`
	Locked   bool       `json:"locked"`
}

func (s CalendarItem) Started(now time.Time) bool {
	loc, err := time.LoadLocation(s.Timezone)
	return err != nil || s.Status == "completed" || s.Date <= now.In(loc).Format(time.DateOnly)
}

func (s *CalendarItem) move(date string, now time.Time, deadline time.Duration) error {
	if s.Date == date && s.ID != 0 {
		return nil
	}
	if s.Locked {
		return errors.New("Нельзя перенести начавшийся этап")
	}
	d, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return errors.New("Некорректная дата")
	}
	s.Date = date
	if s.Started(now) {
		return errors.New("Выберите будущую дату")
	}
	s.Closes, err = RegistrationClosesAt(d, s.Timezone, 9, 0, deadline)
	s.Status = "upcoming"
	if !s.Closes.After(now) {
		s.Status = "registration_closed"
	}
	return err
}

func PlanCalendar(items []CalendarItem, dates map[int64]string, now time.Time, deadline time.Duration) ([]CalendarItem, error) {
	if len(dates) != len(items) {
		return nil, errors.New("Укажите все этапы сезона")
	}
	out := append([]CalendarItem{}, items...)
	for i, s := range out {
		date, ok := dates[s.ID]
		if !ok {
			return nil, errors.New("Этап не найден в сезоне")
		}
		out[i].Locked = s.ID != 0 && (s.Locked || s.Started(now))
		if err := out[i].move(date, now, deadline); err != nil {
			return nil, err
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	for i, s := range out {
		if i > 0 && out[i-1].Date == s.Date {
			return nil, errors.New("Даты этапов совпадают")
		}
		if s.Locked && s.Number != i+1 {
			return nil, errors.New("Нельзя изменить номер прошедшего этапа")
		}
		out[i].Number = i + 1
	}
	return out, nil
}
