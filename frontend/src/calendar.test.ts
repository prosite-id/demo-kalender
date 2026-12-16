import { describe, expect, it } from "vitest";
import { isoDate, monthGrid, monthKey, shiftMonth } from "./calendar";

describe("monthGrid", () => {
  it("starts on the Monday on or before the 1st and covers six weeks", () => {
    // 1 January 2027 is a Friday, so the grid starts on Monday 28 December 2026.
    const cells = monthGrid(2027, 1);
    expect(cells).toHaveLength(42);
    expect(cells[0].date).toBe("2026-12-28");
    expect(cells[41].date).toBe("2027-02-07");
    expect(new Date(cells[0].date).getUTCDay()).toBe(1);
  });

  it("marks only the days of the month as inMonth", () => {
    const cells = monthGrid(2027, 1);
    const inMonth = cells.filter((c) => c.inMonth);
    expect(inMonth).toHaveLength(31);
    expect(inMonth[0]).toEqual({ date: "2027-01-01", day: 1, inMonth: true });
    expect(cells[0].inMonth).toBe(false);
  });

  it("includes the leap day in a leap year", () => {
    const cells = monthGrid(2028, 2);
    expect(cells.some((c) => c.inMonth && c.date === "2028-02-29")).toBe(true);
  });
});

describe("month helpers", () => {
  it("formats YYYY-MM and wraps across years", () => {
    expect(monthKey(2027, 3)).toBe("2027-03");
    expect(shiftMonth(2026, 12, 1)).toEqual({ year: 2027, month: 1 });
    expect(shiftMonth(2027, 1, -1)).toEqual({ year: 2026, month: 12 });
  });

  it("formats a UTC date as YYYY-MM-DD", () => {
    expect(isoDate(new Date(Date.UTC(2027, 2, 15)))).toBe("2027-03-15");
  });
});
