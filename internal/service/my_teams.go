package service

import (
	"context"
	"time"

	"github.com/s95run/cup/internal/repository"
)

type RosterPreviewMember struct {
	AthleteID int64  `json:"athlete_id"`
	Name      string `json:"name"`
	IsMe      bool   `json:"is_me"`
}

type MyTeamStage struct {
	ID                   int64     `json:"id"`
	StageNumber          int       `json:"stage_number"`
	EventCode            string    `json:"event_code"`
	EventName            string    `json:"event_name"`
	StageDate            string    `json:"stage_date"`
	RegistrationClosesAt time.Time `json:"registration_closes_at"`
	Status               string    `json:"status"`
}

type MyTeamView struct {
	ID            int64                 `json:"id"`
	Name          string                `json:"name"`
	Slug          string                `json:"slug"`
	HomeEventCode string                `json:"home_event_code"`
	ClubName      string                `json:"club_name"`
	Relation      string                `json:"relation"`
	CaptainName   string                `json:"captain_name"`
	NextStage     *MyTeamStage          `json:"next_stage"`
	RosterPreview []RosterPreviewMember `json:"roster_preview"`
}

func (c *Cup) MyTeams(ctx context.Context, userID, athleteID int64) ([]MyTeamView, error) {
	rows, err := c.Store.TeamsForAthlete(ctx, userID, athleteID)
	if err != nil {
		return nil, err
	}
	out := make([]MyTeamView, 0, len(rows))
	now := c.now()
	for _, row := range rows {
		view := MyTeamView{
			ID: row.ID, Name: row.Name, Slug: row.Slug,
			HomeEventCode: row.HomeEventCode, ClubName: row.ClubName,
			Relation: row.Relation, CaptainName: row.CaptainName,
			RosterPreview: []RosterPreviewMember{},
		}
		stage, err := c.Store.NextStageForTeam(ctx, row.ID, now)
		if err != nil {
			return nil, err
		}
		if stage != nil {
			view.NextStage = &MyTeamStage{
				ID: stage.ID, StageNumber: stage.StageNumber,
				EventCode: stage.EventCode, EventName: stage.EventName,
				StageDate: stage.StageDate.Format("2006-01-02"),
				RegistrationClosesAt: stage.RegistrationClosesAt,
				Status:               stage.Status,
			}
			members, err := c.Store.RosterMembersForTeamStage(ctx, stage.ID, row.ID)
			if err != nil && err != repository.ErrNotFound {
				return nil, err
			}
			for _, member := range members {
				view.RosterPreview = append(view.RosterPreview, RosterPreviewMember{
					AthleteID: member.S95AthleteID,
					Name:      member.Name,
					IsMe:      member.S95AthleteID == athleteID,
				})
			}
		}
		out = append(out, view)
	}
	return out, nil
}
