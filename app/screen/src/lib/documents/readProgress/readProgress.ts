import { isRecord } from "@/lib/documents/isRecord";
import type { Progress, ProgressResult, Run } from "./type";

function dateOf(value: unknown): Date | undefined {
  if (typeof value !== "string") return undefined;
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? undefined : date;
}

function pagesOf(value: unknown): number[] | undefined {
  if (!Array.isArray(value)) return undefined;
  const pages: number[] = [];
  for (const page of value) {
    if (typeof page !== "number" || !Number.isSafeInteger(page)) return undefined;
    pages.push(page);
  }
  return pages;
}

/** Turns one run as the app sends it into a Run, or undefined when it isn't that shape: a run that ended needs the
 * time it ended, and a failed one its error. */
function parseRun(item: unknown): Run | undefined {
  if (!isRecord(item) || typeof item.run !== "string" || typeof item.cmd !== "string") return undefined;
  const { cmd } = item;
  const pages = item.pages === null ? null : pagesOf(item.pages);
  const pagesDone = pagesOf(item.pagesDone);
  const startedAt = dateOf(item.startedAt);
  const lastAt = dateOf(item.lastAt);
  if (pages === undefined || pagesDone === undefined || startedAt === undefined || lastAt === undefined) return undefined;
  const run = { id: item.run, cmd, pages, pagesDone, startedAt, lastAt };
  switch (item.state) {
    case "running":
      return { ...run, state: "running", endedAt: null, error: null };
    case "done": {
      const endedAt = dateOf(item.endedAt);
      return endedAt === undefined ? undefined : { ...run, state: "done", endedAt, error: null };
    }
    case "failed": {
      const endedAt = dateOf(item.endedAt);
      if (endedAt === undefined || typeof item.error !== "string") return undefined;
      return { ...run, state: "failed", endedAt, error: item.error };
    }
    default:
      return undefined;
  }
}

/** Turns the body of GET api/documents/{id}/progress into the document's progress, or undefined when it isn't that
 * shape. The newest run, the first of `runs`, is the one that stands for the document. */
export function parseProgress(body: unknown): Progress | undefined {
  if (!isRecord(body) || !Array.isArray(body.runs)) return undefined;
  const runs: Run[] = [];
  for (const item of body.runs) {
    const run = parseRun(item);
    if (run === undefined) return undefined;
    runs.push(run);
  }
  if (body.state === "none") return runs.length === 0 ? { state: "none", runs } : undefined;
  const newest = runs[0];
  if (newest === undefined || newest.state !== body.state) return undefined;
  const { cmd } = newest;
  switch (newest.state) {
    case "running":
      return { state: "running", cmd, pages: newest.pages, pagesDone: newest.pagesDone, lastAt: newest.lastAt, runs };
    case "done":
      return { state: "done", cmd, endedAt: newest.endedAt, runs };
    case "failed":
      return { state: "failed", cmd, error: newest.error, endedAt: newest.endedAt, runs };
    default: {
      const unknown: never = newest;
      throw new Error(`no progress for run ${JSON.stringify(unknown)}`);
    }
  }
}

/** Reads where the document with id stands from the app. A failure to reach it or to read it is returned, not thrown;
 * once signal is aborted, it throws. */
export async function readProgress(id: number, signal: AbortSignal): Promise<ProgressResult> {
  let response: Response;
  try {
    response = await fetch(`api/documents/${String(id)}/progress`, { signal });
  } catch (error) {
    if (signal.aborted) throw error;
    if (error instanceof TypeError) return { ok: false, failure: "unreachable" };
    throw error;
  }
  if (response.status === 403) return { ok: false, failure: "refused" };
  if (response.status === 404) return { ok: false, failure: "missing" };
  if (!response.ok) return { ok: false, failure: "server" };
  let body: unknown;
  try {
    body = await response.json();
  } catch (error) {
    if (signal.aborted) throw error;
    if (error instanceof SyntaxError) return { ok: false, failure: "malformed" };
    // The connection broke while the body was arriving.
    if (error instanceof TypeError) return { ok: false, failure: "unreachable" };
    throw error;
  }
  const progress = parseProgress(body);
  return progress === undefined ? { ok: false, failure: "malformed" } : { ok: true, progress };
}
