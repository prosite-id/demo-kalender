import { ApiError, createEvent, deleteEvent, listEvents, type CalendarEvent } from "./api";
import { monthGrid, monthKey, shiftMonth } from "./calendar";

const WEEKDAYS = ["Sen", "Sel", "Rab", "Kam", "Jum", "Sab", "Min"];
const MONTH_NAMES = [
  "Januari", "Februari", "Maret", "April", "Mei", "Juni",
  "Juli", "Agustus", "September", "Oktober", "November", "Desember",
];

const calendarRoot = document.querySelector<HTMLElement>("#calendar");
const form = document.querySelector<HTMLFormElement>("#new-event");
if (!calendarRoot || !form) throw new Error("index.html is missing #calendar or #new-event");

const titleInput = form.querySelector<HTMLInputElement>("#event-title");
const dateInput = form.querySelector<HTMLInputElement>("#event-date");
const descriptionInput = form.querySelector<HTMLTextAreaElement>("#event-description");
const feedback = form.querySelector<HTMLElement>("#event-feedback");
const submitButton = form.querySelector<HTMLButtonElement>("button[type='submit']");
if (!titleInput || !dateInput || !descriptionInput || !feedback || !submitButton) {
  throw new Error("the event form is missing a field");
}

const today = new Date();
let view = { year: today.getFullYear(), month: today.getMonth() + 1 };
let events: CalendarEvent[] = [];
let notice = "";
let saving = false;

/** Creates an element with optional text and class, so user text is never parsed as HTML. */
function node<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  options: { text?: string; className?: string } = {},
): HTMLElementTagNameMap[K] {
  const element = document.createElement(tag);
  if (options.text !== undefined) element.textContent = options.text;
  if (options.className) element.className = options.className;
  return element;
}

function explain(err: unknown, fallback: string): string {
  return err instanceof ApiError ? err.message : fallback;
}

/** Today's date in the browser's own time zone, for the date field's default. */
function localIsoDate(d: Date): string {
  const mm = String(d.getMonth() + 1).padStart(2, "0");
  const dd = String(d.getDate()).padStart(2, "0");
  return `${d.getFullYear()}-${mm}-${dd}`;
}

function renderCalendar(): void {
  const byDate = new Map<string, CalendarEvent[]>();
  for (const e of events) {
    byDate.set(e.date, [...(byDate.get(e.date) ?? []), e]);
  }

  const previous = node("button", { text: "‹ Sebelumnya" });
  const next = node("button", { text: "Berikutnya ›" });
  previous.addEventListener("click", () => move(-1));
  next.addEventListener("click", () => move(1));
  const heading = node("h2", { text: `${MONTH_NAMES[view.month - 1]} ${view.year}` });
  const nav = node("div", { className: "nav" });
  nav.append(previous, heading, next);

  const grid = node("div", { className: "grid" });
  for (const name of WEEKDAYS) {
    grid.append(node("div", { text: name, className: "weekday" }));
  }
  for (const cell of monthGrid(view.year, view.month)) {
    const box = node("div", { className: cell.inMonth ? "cell" : "cell outside" });
    box.append(node("span", { text: String(cell.day), className: "day" }));
    for (const e of byDate.get(cell.date) ?? []) {
      const row = node("div", { className: "event" });
      row.append(node("span", { text: e.title }));
      const remove = node("button", { text: "Hapus", className: "remove" });
      remove.setAttribute("aria-label", `Hapus ${e.title} pada ${e.date}`);
      remove.addEventListener("click", () => void removeEvent(e.id));
      row.append(remove);
      box.append(row);
    }
    grid.append(box);
  }

  const status = node("p", { text: notice, className: "notice" });
  status.setAttribute("role", "status");
  calendarRoot!.replaceChildren(nav, grid, status);
}

async function reload(): Promise<void> {
  try {
    events = await listEvents(monthKey(view.year, view.month));
  } catch (err) {
    notice = explain(err, "Acara tidak bisa dimuat.");
  }
  renderCalendar();
}

function move(delta: number): void {
  view = shiftMonth(view.year, view.month, delta);
  notice = "";
  void reload();
}

async function removeEvent(id: string): Promise<void> {
  try {
    await deleteEvent(id);
    notice = "Acara dihapus.";
  } catch (err) {
    notice = explain(err, "Acara tidak bisa dihapus.");
  }
  await reload();
}

form.addEventListener("submit", async (submitEvent) => {
  submitEvent.preventDefault();
  if (saving) return;
  saving = true;
  submitButton.disabled = true;
  try {
    const created = await createEvent({
      title: titleInput.value,
      description: descriptionInput.value,
      date: dateInput.value,
    });
    titleInput.value = "";
    descriptionInput.value = "";
    feedback.textContent = `"${created.title}" disimpan untuk ${created.date}.`;
    // Show the month of the new event, so it appears on the calendar at once.
    const [year, month] = created.date.split("-").map(Number);
    view = { year, month };
    notice = "";
    await reload();
  } catch (err) {
    feedback.textContent = explain(err, "Acara tidak bisa disimpan.");
  } finally {
    saving = false;
    submitButton.disabled = false;
  }
});

dateInput.value = localIsoDate(today);
void reload();
