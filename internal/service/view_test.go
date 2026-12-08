package service

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStageViewEmptyTeamsJSON(t *testing.T) {
	view := StageView{ID: 1, Teams: []TeamResultView{}}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"teams":[]`) {
		t.Fatalf("expected empty teams array, got %s", raw)
	}
}
