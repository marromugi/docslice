import type { Doubt } from "@/lib/documents/readPage";

/** The areas a doubt is about: those it names and the one a flow question is inside, in order, each once. */
export function doubtAreas(doubt: Doubt): number[] {
  const areas = new Set(doubt.areas);
  if (doubt.within !== null) areas.add(doubt.within);
  return [...areas].sort((a, b) => a - b);
}
