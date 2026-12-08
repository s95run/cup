import type { StageSummary } from "../types";

/** Pick the stage that should headline the home page. */
export function pickFeaturedStage(stages: StageSummary[], now = Date.now()): StageSummary | null {
  if (stages.length === 0) return null;
  const open = stages
    .filter((stage) => stage.status === "upcoming" && new Date(stage.registration_closes_at).getTime() > now)
    .sort((a, b) => a.stage_number - b.stage_number);
  if (open.length) return open[0];

  const upcoming = stages
    .filter((stage) => stage.status === "upcoming" || stage.status === "registration_closed")
    .sort((a, b) => a.stage_number - b.stage_number);
  if (upcoming.length) return upcoming[0];

  const completed = stages
    .filter((stage) => stage.status === "completed")
    .sort((a, b) => b.stage_number - a.stage_number);
  if (completed.length) return completed[0];

  return [...stages].sort((a, b) => a.stage_number - b.stage_number)[0];
}

export function stageStatusLabel(stage: StageSummary, now = Date.now()): string {
  if (stage.status === "completed") return "протокол";
  if (stage.status === "upcoming" && new Date(stage.registration_closes_at).getTime() > now) return "запись";
  if (stage.status === "registration_closed" || stage.status === "upcoming") return "скоро";
  return stage.status;
}
