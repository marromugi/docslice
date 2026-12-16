import { useCallback } from "react";
import { usePolled } from "@/hooks/documents/usePolled";
import { readProgress } from "@/lib/documents/readProgress";
import type { ProgressState } from "./type";

/** Where the document stands, kept current while the component is on screen. */
export function useProgress(id: number): ProgressState {
  const read = useCallback((signal: AbortSignal) => readProgress(id, signal), [id]);
  const { value, failure } = usePolled(read);
  if (failure !== null) return { status: "failed", failure };
  return value === undefined ? { status: "loading" } : { status: "loaded", progress: value };
}
