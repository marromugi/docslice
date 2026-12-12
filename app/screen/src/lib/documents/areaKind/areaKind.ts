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

/** The class that colors an area of kind: its frame and tag draw in the current color. */
export function areaKind(kind: string): string {
  return Object.hasOwn(colors, kind) ? (colors[kind] ?? "text-kind-other") : "text-kind-other";
}

/** Every kind of area build knows, in the order the CLI offers them. */
export const areaKinds: readonly string[] = Object.keys(colors);
