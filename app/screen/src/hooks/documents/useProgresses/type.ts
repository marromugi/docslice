import type { Progress, ProgressFailure } from "@/lib/documents/readProgress";

export type ProgressState =
  | { status: "loading" }
  | { status: "loaded"; progress: Progress }
  | { status: "failed"; failure: ProgressFailure };
