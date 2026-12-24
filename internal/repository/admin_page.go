package repository

import (
	"context"
	"encoding/json"
)

type AdminFilter struct {
	Stage         int64
	Search, Home  string
	Limit, Offset int
	Protocol      bool
}

// Restrict rosters and bonus details to the current page; count all matching athletes.
const adminPageSQL = `
WITH matching AS (
 SELECT t.id,t.name,t.slug,t.home_event_code,t.club_name,t.captain_user_id,
 u.name captain_name,u.s95_athlete_id captain_athlete_id,r.id registration_id,r.submitted_at,
 res.rank,COALESCE(res.base_points,0) base_points,COALESCE(res.total_points,0) total_points,
 res.avg_time_ds,res.is_disqualified disqualified,
 (SELECT count(*) FROM stage_roster_members m WHERE m.registration_id=r.id) size
 FROM teams t JOIN users u ON u.id=t.captain_user_id
 LEFT JOIN stage_registrations r ON r.team_id=t.id AND r.stage_id=$1
 LEFT JOIN stage_team_results res ON res.registration_id=r.id
 WHERE ($1=0 OR r.id IS NOT NULL) AND ($2='' OR t.home_event_code=$2)
 AND ($3='' OR strpos(lower(concat_ws(' ',t.name,t.club_name,u.name)),lower($3))>0 OR EXISTS(
 SELECT 1 FROM stage_roster_members m WHERE m.registration_id=r.id AND strpos(lower(m.athlete_name),lower($3))>0))
), page AS (
 SELECT * FROM matching ORDER BY CASE WHEN $6 THEN rank END NULLS LAST,name,id LIMIT $4 OFFSET $5
)
SELECT json_build_object('total',(SELECT count(*) FROM matching),'athletes',(SELECT COALESCE(sum(size),0) FROM matching),
 'items',COALESCE((SELECT json_agg(to_jsonb(p)||jsonb_build_object(
 'members',COALESCE((SELECT json_agg(json_build_object('athlete_id',m.s95_athlete_id,'name',m.athlete_name,
 'home_event',m.home_event_snapshot) ORDER BY m.id) FROM stage_roster_members m WHERE m.registration_id=p.registration_id),'[]'),
 'bonuses',COALESCE((SELECT json_agg(json_build_object('id',b.id,'reason',b.reason,'points',b.points) ORDER BY b.id)
 FROM stage_bonus_awards b WHERE b.registration_id=p.registration_id),'[]'))
 ORDER BY CASE WHEN $6 THEN p.rank END NULLS LAST,p.name,p.id) FROM page p),'[]'))`

func (s *Store) AdminPage(ctx context.Context, f AdminFilter) (json.RawMessage, error) {
	var data []byte
	err := s.pool.QueryRow(ctx, adminPageSQL, f.Stage, f.Home, f.Search, f.Limit, f.Offset, f.Protocol).Scan(&data)
	return data, err
}

func (s *Store) StagePublished(ctx context.Context, id int64) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT se.is_published FROM stages s JOIN seasons se ON se.id=s.season_id
 WHERE s.id=$1`, id).Scan(&ok)
	return ok, mapErr(err)
}
