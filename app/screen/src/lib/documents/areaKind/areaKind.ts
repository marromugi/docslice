/** The text color each kind of area is drawn in, as the class that sets it; a kind build adds later is drawn as other. */
const colors: Record<string, string> = {
  title: "text-kind-title",
  text: "text-kind-text",
  table: "text-kind-table",
  form: "text-kind-form",
  figure: "text-kind-figure",
  flow: "text-kind-flow",
  image: "text-kind-image",
  note: "text-kind-note",
  other: "text-kind-other",
};

/** The kinds only a box a person draws has: omit, what the document needs not hold, and ?, left open
 * (next/internal/marks). */
const boxOnly: Record<string, string> = {
  omit: "text-kind-omit",
  "?": "text-kind-unsure",
};

/** The class that colors an area or a drawn box of kind: its frame and tag draw in the current color. */
export function areaKind(kind: string): string {
  if (Object.hasOwn(colors, kind)) return colors[kind] ?? "text-kind-other";
  if (Object.hasOwn(boxOnly, kind)) return boxOnly[kind] ?? "text-kind-other";
  return "text-kind-other";
}

/** Every kind of area build knows, in the order the CLI offers them. */
export const areaKinds: readonly string[] = Object.keys(colors);

/** Every kind a drawn box can have, in the order the CLI's areas.html offers them. */
export const boxKinds: readonly string[] = [...areaKinds, ...Object.keys(boxOnly)];
