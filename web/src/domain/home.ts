import type { MyTeam, StageSummary } from "../types";

export function localDay(stage: StageSummary, now: number) {
  return new Intl.DateTimeFormat("sv-SE", {
    timeZone: stage.timezone || "Europe/Moscow",
  }).format(now);
}

export function isOpen(stage: StageSummary, now: number) {
  return stage.status === "upcoming" && now < Date.parse(stage.registration_closes_at);
}

export function seasonState(stages: StageSummary[], now: number) {
  const ordered = [...stages].sort((a,b) => a.stage_date.localeCompare(b.stage_date) || a.stage_number-b.stage_number);
  const past = ordered.filter(s => s.status === "completed" || s.stage_date.slice(0,10) < localDay(s,now));
  const pending = past.filter(s => s.status !== "completed");
  return {
    ordered, pending,
    previous: past[past.length-1],
    next: ordered.find(s => !past.includes(s)),
    count: past.length,
    finished: past.length > 0 && past.length === ordered.length && !pending.length,
  };
}

export function stageAction(stage: StageSummary, now: number, logged: boolean,
  role?: MyTeam["relation"], registered = false, member = false) {
  if (!isOpen(stage, now)) return "list";
  if (!logged) return "login";
  if (role === "captain") return registered ? "edit" : "register";
  if (member) return "roster";
  return role ? "team" : "create";
}

export function visibleRows<T extends {team_id:number}>(rows: T[], ids: number[], full: boolean) {
  return full ? rows : rows.filter((row,index) => index < 10 || ids.includes(row.team_id));
}

export function requestedId(items: {id:number}[], id: unknown) {
  if (id == null) return items.length === 1 ? items[0].id : 0;
  return items.find(item => String(item.id) === id)?.id ?? 0;
}

export function rememberStage(id: number) {
  sessionStorage.setItem("cup-login-stage", id + ":" + (Date.now() + 900000));
}
