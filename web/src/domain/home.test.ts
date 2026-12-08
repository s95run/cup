import { describe, expect, it } from "vitest";
import { pickFeaturedStage, stageStatusLabel } from "./home";
import type { StageSummary } from "../types";

function stage(partial: Partial<StageSummary> & Pick<StageSummary, "id" | "stage_number" | "status">): StageSummary {
  return {
    season_id: 1,
    event_code: "x",
    event_name: "Этап",
    timezone: "Europe/Moscow",
    stage_date: "2026-06-01",
    registration_closes_at: "2026-05-25T06:00:00Z",
    ...partial,
  };
}

describe("pickFeaturedStage", () => {
  const now = Date.parse("2026-05-01T00:00:00Z");

  it("prefers open registration", () => {
    const stages = [
      stage({ id: 1, stage_number: 1, status: "completed", registration_closes_at: "2026-04-01T06:00:00Z" }),
      stage({ id: 2, stage_number: 2, status: "upcoming", registration_closes_at: "2026-05-20T06:00:00Z" }),
      stage({ id: 3, stage_number: 3, status: "upcoming", registration_closes_at: "2026-06-20T06:00:00Z" }),
    ];
    expect(pickFeaturedStage(stages, now)?.id).toBe(2);
  });

  it("falls back to latest completed", () => {
    const stages = [
      stage({ id: 1, stage_number: 1, status: "completed" }),
      stage({ id: 2, stage_number: 2, status: "completed" }),
    ];
    expect(pickFeaturedStage(stages, now)?.id).toBe(2);
  });
});

describe("stageStatusLabel", () => {
  it("labels open registration", () => {
    const s = stage({
      id: 1,
      stage_number: 1,
      status: "upcoming",
      registration_closes_at: "2099-01-01T00:00:00Z",
    });
    expect(stageStatusLabel(s)).toBe("запись");
  });
});
