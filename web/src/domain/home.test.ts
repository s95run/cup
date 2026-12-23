import { describe, expect, it } from "vitest";
import { seasonState, stageAction, visibleRows } from "./home";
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

const now = Date.parse("2026-06-01T10:00Z");
const today = stage({id: 1, stage_number: 1, status: "registration_closed"});
const future = {...today, id: 2, stage_number: 2, stage_date: "2026-07-04", status:"upcoming",
  registration_closes_at:"2026-07-03T15:00Z"};
describe("season", () => {
  it("keeps today's stage even when another is open", () => {
    expect(seasonState([future,today],now).next).toBe(today);
  });
  it("waits for the protocol while showing next start", () => {
    const s = seasonState([today,future],now+86400000);
    expect(s.previous).toBe(today);
    expect(s.next).toBe(future);
    expect(s.finished).toBe(false);
  });
  it("finishes only after all protocols", () => {
    expect(seasonState([],now).finished).toBe(false);
    expect(seasonState([today],now+86400000).finished).toBe(false);
    expect(seasonState([{...today,status:"completed"}],now).finished).toBe(true);
  });
  it("uses local date", () => {
    expect(seasonState([today],Date.parse("2026-06-01T21:00Z")).previous).toBe(today);
  });
  it("closes at deadline", () => {
    expect(stageAction(future,Date.parse(future.registration_closes_at),false)).toBe("list");
  });
  it.each([
    [false,undefined,false,false,"login"],[true,undefined,false,false,"create"],
    [true,"captain",false,false,"register"],[true,"captain",true,false,"edit"],
    [true,"member",true,true,"roster"],[true,"member",true,false,"team"],
  ] as const)("action %s %s %s %s", (logged,role,registered,member,result) => {
    expect(stageAction(future,now,logged,role,registered,member)).toBe(result);
  });
  it("retains own rows once", () => {
    const rows = Array.from({length:15},(_,team_id)=>({team_id}));
    expect(visibleRows(rows,[1,14],false)).toEqual([...rows.slice(0,10),rows[14]]);
    expect(visibleRows(rows,[],true)).toEqual(rows);
  });
});

import { requestedId } from "./home";
it("does not substitute a different team or stage for an invalid link", () => {
  expect(requestedId([{id:1},{id:2}], "2")).toBe(2);
  expect(requestedId([{id:1}], "2")).toBe(0);
  expect(requestedId([{id:1}], undefined)).toBe(1);
  expect(requestedId([{id:1},{id:2}], undefined)).toBe(0);
});

it("recognizes Go time.Time as a calendar date on race day", () => {
  const race = {...today,stage_date:"2026-06-01T00:00:00Z"};
  expect(race.stage_date.slice(0,10)).toBe("2026-06-01");
  expect(seasonState([race],now).next).toBe(race);
});
