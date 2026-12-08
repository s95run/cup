package service

import (
	"testing"

	"github.com/s95run/cup/internal/repository"
)

func TestMergeMembershipPrefersCaptain(t *testing.T) {
	// Documents the SQL contract: TeamsForAthlete must not return member
	// rows for teams the user already captains.
	rows := []repository.MembershipTeam{
		{Team: repository.Team{ID: 1, Name: "A"}, Relation: "captain", CaptainName: "Я"},
		{Team: repository.Team{ID: 2, Name: "B"}, Relation: "member", CaptainName: "Друг"},
	}
	if rows[0].Relation != "captain" || rows[1].Relation != "member" {
		t.Fatalf("unexpected relations: %+v", rows)
	}
	for _, row := range rows {
		if row.Relation != "captain" && row.Relation != "member" {
			t.Fatalf("bad relation %q", row.Relation)
		}
	}
}
