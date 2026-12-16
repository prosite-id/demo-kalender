/** One event as the backend returns it. */
export interface CalendarEvent {
  id: string;
  title: string;
  description: string;
  /** YYYY-MM-DD. */
  date: string;
  created_at: string;
}

/** What the form sends to create an event. */
export interface NewEvent {
  title: string;
  description: string;
  date: string;
}

/** A failed request. The message is the server's sentence, already written for the user. */
export class ApiError extends Error {}

async function failure(res: Response): Promise<ApiError> {
  try {
    const body = (await res.json()) as { error?: string };
    return new ApiError(body.error ?? "Permintaan gagal.");
  } catch {
    return new ApiError("Permintaan gagal.");
  }
}

/** Events of one month, YYYY-MM. */
export async function listEvents(month: string): Promise<CalendarEvent[]> {
  const res = await fetch(`/v1/events?month=${encodeURIComponent(month)}`);
  if (!res.ok) throw await failure(res);
  const body = (await res.json()) as { events: CalendarEvent[] };
  return body.events;
}

export async function createEvent(input: NewEvent): Promise<CalendarEvent> {
  const res = await fetch("/v1/events", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
  if (!res.ok) throw await failure(res);
  return (await res.json()) as CalendarEvent;
}

/** Deleting an event that is already gone counts as done. */
export async function deleteEvent(id: string): Promise<void> {
  const res = await fetch(`/v1/events/${encodeURIComponent(id)}`, { method: "DELETE" });
  if (!res.ok && res.status !== 404) throw await failure(res);
}
