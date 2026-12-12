import type { ReadFailure } from "@/lib/documents/getJson";

/** One run of a docslice command on the document. `pages` is null for a command that names no pages. */
export type Run = {
  /** The run's own id, as the CLI gave it. */
  id: string;
  cmd: string;
  pages: number[] | null;
  pagesDone: number[];
  startedAt: Date;
  lastAt: Date;
} & (
  | { state: "running"; endedAt: null; error: null }
  | { state: "done"; endedAt: Date; error: null }
  | { state: "failed"; endedAt: Date; error: string }
);

/** Where a document's slicing stands: its newest run, or none read in yet; and every run, newest first. */
export type Progress = { runs: Run[] } & (
  | { state: "none" }
  | { state: "running"; cmd: string; pages: number[] | null; pagesDone: number[]; lastAt: Date }
  | { state: "done"; cmd: string; endedAt: Date }
  | { state: "failed"; cmd: string; error: string; endedAt: Date }
);


/** Why a document's progress couldn't be had. `missing`: the app holds no such document. */
export type ProgressFailure = ReadFailure;

export type ProgressResult = { ok: true; progress: Progress } | { ok: false; failure: ProgressFailure };
