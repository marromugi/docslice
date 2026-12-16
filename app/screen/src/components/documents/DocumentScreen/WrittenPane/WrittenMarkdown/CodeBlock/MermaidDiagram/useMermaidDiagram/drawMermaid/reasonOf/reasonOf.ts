/** The first line of what mermaid threw, which names the line of the diagram it stopped at. */
export function reasonOf(error: unknown): string {
  const said = error instanceof Error ? error.message : String(error);
  return (said.split("\n")[0] ?? "").replace(/:\s*$/, "") || "mermaid gave no reason";
}
