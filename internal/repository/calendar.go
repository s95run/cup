package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/s95run/cup/internal/domain"
)

type Calendar struct {
	seasonID int64
	Version  int64                 `json:"version"`
	Stages   []domain.CalendarItem `json:"stages"`
}
type StageChange struct {
	ID   int64  `json:"id"`
	Date string `json:"stage_date"`
	Code string `json:"event_code"`
}

type ScheduleInput struct {
	Version int64         `json:"version"`
	Stages  []StageChange `json:"stages"`
}

func readCalendar(ctx context.Context, tx pgx.Tx, id int64) (Calendar, error) {
	var c Calendar
	c.seasonID = id
	c.Stages = []domain.CalendarItem{}
	err := tx.QueryRow(ctx, "SELECT schedule_version FROM seasons WHERE id=$1 FOR UPDATE", id).Scan(&c.Version)
	if err != nil {
		return c, mapErr(err)
	}
	rows, err := tx.Query(ctx, `SELECT s.id,s.stage_number,to_char(s.stage_date,'YYYY-MM-DD'),s.event_code,l.name,l.timezone,
 s.status,s.registration_closes_at,s.s95_activity_id IS NOT NULL,s.s95_activity_updated_at,
 (SELECT count(*) FROM stage_registrations r WHERE r.stage_id=s.id)
 FROM stages s JOIN locations_cache l ON l.code_name=s.event_code
 WHERE s.season_id=$1 ORDER BY s.stage_number FOR UPDATE OF s`, id)
	if err != nil {
		return c, err
	}
	defer rows.Close()
	for rows.Next() {
		var s domain.CalendarItem
		s.SeasonID = id
		if err := rows.Scan(&s.ID, &s.Number, &s.Date, &s.Code, &s.Name, &s.Timezone, &s.Status, &s.Closes, &s.Locked, &s.Updated, &s.Count); err != nil {
			return c, err
		}
		s.Locked = s.Locked || s.Started(time.Now())
		c.Stages = append(c.Stages, s)
	}
	return c, rows.Err()
}

func (c *Calendar) plan(ctx context.Context, tx pgx.Tx, req ScheduleInput, deadline time.Duration) error {
	if req.Version != c.Version {
		return ErrConflict
	}
	dates := map[int64]string{}
	for _, s := range req.Stages {
		if _, ok := dates[s.ID]; ok {
			return errors.New("повтор этапа")
		}
		dates[s.ID] = s.Date
		if s.ID != 0 {
			continue
		}
		var row domain.CalendarItem
		row.Code = s.Code
		row.SeasonID = c.seasonID
		err := tx.QueryRow(ctx, "SELECT name,timezone FROM locations_cache WHERE code_name=$1 AND active", s.Code).Scan(&row.Name, &row.Timezone)
		if err != nil {
			return mapErr(err)
		}
		c.Stages = append(c.Stages, row)
	}
	next, err := domain.PlanCalendar(c.Stages, dates, time.Now(), deadline)
	if err == nil {
		c.Stages = next
	}
	return err
}

func writeCalendar(ctx context.Context, tx pgx.Tx, id int64, c Calendar) error {
	// Temporarily move existing numbers outside the positive range under the season lock.
	if _, err := tx.Exec(ctx, "UPDATE stages SET stage_number=-stage_number WHERE season_id=$1", id); err != nil {
		return err
	}
	var batch pgx.Batch
	for _, s := range c.Stages {
		if s.ID == 0 {
			batch.Queue(`INSERT INTO stages(season_id,event_code,stage_date,stage_number,registration_closes_at,status)
 VALUES($1,$2,$3::text::date,$4,$5,$6)`, id, s.Code, s.Date, s.Number, s.Closes, s.Status)
		} else {
			batch.Queue(`UPDATE stages SET stage_date=$2::text::date,stage_number=$3,registration_closes_at=$4,status=$5
 WHERE id=$1`, s.ID, s.Date, s.Number, s.Closes, s.Status)
		}
	}
	batch.Queue("UPDATE seasons SET schedule_version=schedule_version+1 WHERE id=$1", id)
	return mapErr(tx.SendBatch(ctx, &batch).Close())
}

func (s *Store) Calendar(ctx context.Context, id int64, req *ScheduleInput, deadline time.Duration, save bool) (Calendar, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Calendar{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	c, err := readCalendar(ctx, tx, id)
	if err != nil || req == nil {
		return c, err
	}
	if err = c.plan(ctx, tx, *req, deadline); err != nil || !save {
		return c, err
	}
	if err = writeCalendar(ctx, tx, id, c); err != nil {
		return c, err
	}
	c, err = readCalendar(ctx, tx, id)
	if err != nil {
		return c, err
	}
	return c, tx.Commit(ctx)
}
