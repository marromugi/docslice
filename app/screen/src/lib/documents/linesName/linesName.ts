/** Lines of page.md as a person reads them: "line 3", "lines 3–4". */
export function linesName({ from, to }: { from: number; to: number }): string {
  return from === to ? `line ${String(from)}` : `lines ${String(from)}–${String(to)}`;
}
