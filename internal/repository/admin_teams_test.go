package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/s95run/cup/internal/config"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	cfg := config.DBConfig{
		Host: "localhost", Port: 5433, DBName: "cup_dev", User: "cup_app",
		Password: "cup_app_dev", SSLMode: "disable", Schema: "cup",
	}
	if port := os.Getenv("CUP_DB_PORT"); os.Getenv("GITHUB_ACTIONS") == "true" && port != "" {
		n, err := strconv.Atoi(port)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Port = n
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := NewPool(ctx, cfg)
	if err != nil {
		if os.Getenv("GITHUB_ACTIONS") == "true" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	if err := pool.Ping(ctx); err != nil {
		if os.Getenv("GITHUB_ACTIONS") == "true" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	if err := RunMigrations(ctx, cfg, "../../migrations"); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestAdminUpdateTeamChangesCaptain(t *testing.T) {
	pool := testPool(t)
	store := NewStore(pool)
	ctx := context.Background()
	suffix := time.Now().UnixNano()

	_, _ = pool.Exec(ctx, `
		INSERT INTO locations_cache (code_name, name, town)
		VALUES ('admin-test-loc', 'Admin Test', 'Москва')
		ON CONFLICT (code_name) DO NOTHING`)

	captainA, err := store.EnsureUser(ctx, User{S95AthleteID: suffix, Name: "Капитан A", Role: "user"})
	if err != nil {
		t.Fatal(err)
	}
	captainB, err := store.EnsureUser(ctx, User{S95AthleteID: suffix + 1, Name: "Капитан B", Role: "user"})
	if err != nil {
		t.Fatal(err)
	}
	team, err := store.CreateTeam(ctx, Team{
		Name: "Admin Update", Slug: fmt.Sprintf("admin-upd-%d", suffix),
		HomeEventCode: "admin-test-loc", CaptainUserID: captainA.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM teams WHERE id = $1`, team.ID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, captainA.ID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, captainB.ID)
	})

	if err := store.AdminUpdateTeam(ctx, Team{
		ID: team.ID, Name: "Admin Update Renamed", HomeEventCode: "admin-test-loc",
		ClubName: "Клуб", CaptainUserID: captainB.ID,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := store.TeamByID(ctx, team.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.CaptainUserID != captainB.ID {
		t.Fatalf("captain_user_id=%d want %d", got.CaptainUserID, captainB.ID)
	}
	if got.Name != "Admin Update Renamed" || got.ClubName != "Клуб" {
		t.Fatalf("unexpected team: %+v", got)
	}
	if got.Slug != team.Slug {
		t.Fatalf("slug changed: %q -> %q", team.Slug, got.Slug)
	}
}

func TestDeleteTeamBlocksWhenRegistrationExists(t *testing.T) {
	pool := testPool(t)
	store := NewStore(pool)
	ctx := context.Background()
	suffix := time.Now().UnixNano()

	_, _ = pool.Exec(ctx, `
		INSERT INTO locations_cache (code_name, name, town)
		VALUES ('admin-test-loc', 'Admin Test', 'Москва')
		ON CONFLICT (code_name) DO NOTHING`)

	user, err := store.EnsureUser(ctx, User{S95AthleteID: suffix + 10, Name: "Капитан Del", Role: "user"})
	if err != nil {
		t.Fatal(err)
	}
	season, err := store.CreateSeason(ctx, Season{
		Year: int(3100 + suffix%100000), Slug: fmt.Sprintf("adm-del-%d", suffix),
		Title: "delete test", ScoringMode: "dynamic_n", MinStages: 2, Published: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	stage, err := store.CreateStage(ctx, Stage{
		SeasonID: season.ID, StageNumber: 1, EventCode: "admin-test-loc",
		StageDate:            time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
		RegistrationClosesAt: time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	withReg, err := store.CreateTeam(ctx, Team{
		Name: "With Reg", Slug: fmt.Sprintf("adm-with-%d", suffix),
		HomeEventCode: "admin-test-loc", CaptainUserID: user.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	empty, err := store.CreateTeam(ctx, Team{
		Name: "Empty", Slug: fmt.Sprintf("adm-empty-%d", suffix),
		HomeEventCode: "admin-test-loc", CaptainUserID: user.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO stage_registrations (stage_id, team_id) VALUES ($1, $2)`,
		stage.ID, withReg.ID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM stage_registrations WHERE team_id = $1`, withReg.ID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM teams WHERE id = $1`, withReg.ID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM teams WHERE id = $1`, empty.ID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM seasons WHERE id = $1`, season.ID)
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, user.ID)
	})

	if err := store.DeleteTeam(ctx, withReg.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("delete with registration: %v, want ErrConflict", err)
	}
	if err := store.DeleteTeam(ctx, empty.ID); err != nil {
		t.Fatalf("delete without registration: %v", err)
	}
	if _, err := store.TeamByID(ctx, empty.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty team still present: %v", err)
	}
}
