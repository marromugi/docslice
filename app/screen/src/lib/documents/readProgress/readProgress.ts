import { isRecord } from "@/lib/documents/isRecord";
import type { Progress, ProgressResult } from "./type";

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

/** Turns the body of GET api/documents/{id}/progress into the document's progress, or undefined when it isn't that
 * shape. The newest run, the first of `runs`, is the one that stands for the document. */
export function parseProgress(body: unknown): Progress | undefined {
  if (!isRecord(body) || !Array.isArray(body.runs)) return undefined;
  if (body.state === "none") return body.runs.length === 0 ? { state: "none" } : undefined;
  const newest: unknown = body.runs[0];
  if (!isRecord(newest) || newest.state !== body.state || typeof newest.cmd !== "string") return undefined;
  const { cmd } = newest;
  switch (newest.state) {
    case "running": {
      const pages = newest.pages === null ? null : pagesOf(newest.pages);
      const pagesDone = pagesOf(newest.pagesDone);
      const lastAt = dateOf(newest.lastAt);
      if (pages === undefined || pagesDone === undefined || lastAt === undefined) return undefined;
      return { state: "running", cmd, pages, pagesDone, lastAt };
    }
    case "done": {
      const endedAt = dateOf(newest.endedAt);
      return endedAt === undefined ? undefined : { state: "done", cmd, endedAt };
    }
    case "failed": {
      const endedAt = dateOf(newest.endedAt);
      if (endedAt === undefined || typeof newest.error !== "string") return undefined;
      return { state: "failed", cmd, error: newest.error, endedAt };
    }
    default:
      return undefined;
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
