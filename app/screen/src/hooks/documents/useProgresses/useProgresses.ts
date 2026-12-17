import { useCallback, useMemo } from "react";
import { usePolled } from "@/hooks/documents/usePolled";
import type { Read } from "@/lib/documents/getJson";
import { type Progress, readProgress } from "@/lib/documents/readProgress";
import type { ProgressState } from "./type";

/** Where each document of ids stands, kept current while the component is on screen. All of them are read together, so
 * one read is out at a time however many there are. */
export function useProgresses(ids: readonly number[]): ReadonlyMap<number, ProgressState> {
  const key = ids.join(",");
  const read = useCallback(
    async (signal: AbortSignal): Promise<Read<Map<number, Read<Progress>>>> => {
      const asked = key === "" ? [] : key.split(",").map(Number);
      const reads = await Promise.all(asked.map(async (id) => [id, await readProgress(id, signal)] as const));
      return { ok: true, value: new Map(reads) };
    },
    [key],
  );
  const { value, failure } = usePolled(read);
  return useMemo(() => {
    const states = new Map<number, ProgressState>();
    for (const id of key === "" ? [] : key.split(",").map(Number)) {
      const one = value?.get(id);
      states.set(
        id,
        failure !== null ? { status: "failed", failure } : one === undefined ? { status: "loading" } : one.ok ? { status: "loaded", progress: one.value } : { status: "failed", failure: one.failure },
      );
    }
    return states;
  }, [key, value, failure]);
}
