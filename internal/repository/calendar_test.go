package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestCalendarTransaction(t *testing.T) {
	pool := testPool(t)
	defer pool.Close()
	ctx := context.Background()
	s := NewStore(pool)
	key := fmt.Sprintf("calendar-%d", time.Now().UnixNano())
	season, err := s.CreateSeason(ctx, Season{Year: 2099, Title: key, Slug: key, Published: true})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = pool.Exec(ctx, "DELETE FROM seasons WHERE id=$1", season.ID) }()
	if _, err = pool.Exec(ctx, "INSERT INTO locations_cache(code_name,name) VALUES($1,$1)", key); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, "DELETE FROM stages WHERE season_id=$1", season.ID)
		_, _ = pool.Exec(ctx, "DELETE FROM locations_cache WHERE code_name=$1", key)
	}()
	ids := []int64{}
	for i := 1; i <= 2; i++ {
		d := time.Date(2099, time.Month(i), 10, 0, 0, 0, 0, time.UTC)
		stage, e := s.CreateStage(ctx, Stage{SeasonID: season.ID, StageNumber: i, EventCode: key, StageDate: d, RegistrationClosesAt: d.Add(-168 * time.Hour)})
		if e != nil {
			t.Fatal(e)
		}
		ids = append(ids, stage.ID)
	}
	c, err := s.Calendar(ctx, season.ID, nil, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	req := ScheduleInput{Version: c.Version, Stages: []StageChange{{ID: ids[1], Date: "2099-01-10"}, {ID: ids[0], Date: "2099-02-10"}}}
	for _, save := range []bool{false, true} {
		result, e := s.Calendar(ctx, season.ID, &req, 168*time.Hour, save)
		if e != nil || len(result.Stages) != 2 || result.Stages[0].ID != ids[1] {
			t.Fatalf("save %v: %+v %v", save, result, e)
		}
	}
	if _, err = s.Calendar(ctx, season.ID, &req, 0, true); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale update: %v", err)
	}
	for _, stage := range []int64{0, ids[0]} {
		data, e := s.AdminPage(ctx, AdminFilter{Stage: stage, Limit: 25, Search: key})
		if e != nil || !json.Valid(data) {
			t.Fatalf("page %s: %v", data, e)
		}
	}
}
