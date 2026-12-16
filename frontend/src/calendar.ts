/** One cell of the month grid. */
export interface Cell {
  /** ISO date, YYYY-MM-DD. */
  date: string;
  /** Day of the month, 1 to 31. */
  day: number;
  /** False for the days that spill in from the previous or next month. */
  inMonth: boolean;
}

/** Six weeks (42 cells) that cover a month, starting on the Monday on or before the 1st. */
export function monthGrid(year: number, month: number): Cell[] {
  const firstWeekday = (new Date(Date.UTC(year, month - 1, 1)).getUTCDay() + 6) % 7; // Monday = 0
  const cells: Cell[] = [];
  for (let i = 0; i < 42; i++) {
    const d = new Date(Date.UTC(year, month - 1, 1 - firstWeekday + i));
    cells.push({ date: isoDate(d), day: d.getUTCDate(), inMonth: d.getUTCMonth() === month - 1 });
  }
  return cells;
}

/** YYYY-MM for a month, the form the events API expects. */
export function monthKey(year: number, month: number): string {
  return `${year}-${String(month).padStart(2, "0")}`;
}

/** YYYY-MM-DD of a UTC date. */
export function isoDate(d: Date): string {
  return d.toISOString().slice(0, 10);
}

/** Moves a year and month (month 1 to 12) by whole months, across year boundaries. */
export function shiftMonth(year: number, month: number, delta: number): { year: number; month: number } {
  const d = new Date(Date.UTC(year, month - 1 + delta, 1));
  return { year: d.getUTCFullYear(), month: d.getUTCMonth() + 1 };
}
