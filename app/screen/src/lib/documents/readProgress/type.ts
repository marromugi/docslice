/** Where a document's slicing stands: its newest run, or none read in yet. */
export type Progress =
  | { state: "none" }
  | { state: "running"; cmd: string; pages: number[] | null; pagesDone: number[]; lastAt: Date }
  | { state: "done"; cmd: string; endedAt: Date }
  | { state: "failed"; cmd: string; error: string; endedAt: Date };

/** Why a document's progress couldn't be had. `missing`: the app holds no such document. */
export type ProgressFailure = "unreachable" | "refused" | "missing" | "server" | "malformed";

export type ProgressResult = { ok: true; progress: Progress } | { ok: false; failure: ProgressFailure };
