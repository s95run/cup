import { describe, expect, it } from "vitest";
import { formatAthleteCode, formatAthleteLabel } from "./format";

describe("formatAthleteCode", () => {
  it("prefixes A", () => {
    expect(formatAthleteCode(770000101)).toBe("A770000101");
  });

  it("skips empty codes", () => {
    expect(formatAthleteCode(0)).toBe("");
    expect(formatAthleteCode(null)).toBe("");
    expect(formatAthleteCode(undefined)).toBe("");
  });
});

describe("formatAthleteLabel", () => {
  it("joins name, home event and A-code", () => {
    expect(
      formatAthleteLabel({
        name: "Анна ИВАНОВА",
        home_event_name: "Ангарские пруды",
        code: 770000101,
      }),
    ).toBe("Анна ИВАНОВА · Ангарские пруды · A770000101");
  });

  it("falls back to home_event_code", () => {
    expect(
      formatAthleteLabel({
        name: "Олег",
        home_event_code: "cherkizovo",
        code: 12,
      }),
    ).toBe("Олег · cherkizovo · A12");
  });

  it("omits missing parts", () => {
    expect(formatAthleteLabel({ name: "Тест" })).toBe("Тест");
  });
});
