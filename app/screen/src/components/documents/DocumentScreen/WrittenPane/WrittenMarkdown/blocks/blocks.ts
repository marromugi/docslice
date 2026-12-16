import rehypeRaw from "rehype-raw";
import rehypeSanitize, { defaultSchema } from "rehype-sanitize";

const raw = rehypeRaw();
/** What GitHub lets through, and the underline the CLI writes. */
const sanitize = rehypeSanitize({ ...defaultSchema, tagNames: [...(defaultSchema.tagNames ?? []), "u"] });

type Root = Parameters<typeof raw>[0];
type File = Parameters<typeof raw>[1];
type Child = Root["children"][number];

/** What a block is, for a person. */
function kindOf(node: Root | Child): string | null {
  if (node.type === "element") {
    if (node.tagName === "table") return "table";
    if (node.tagName === "img") return "picture";
    const { className, href } = node.properties;
    if (Array.isArray(className) && className.includes("language-mermaid")) return "chart";
    if (typeof href === "string" && /^[^:]*\.html?$/i.test(href)) return "screen";
  }
  if (!("children" in node)) return null;
  for (const child of node.children) {
    const kind = kindOf(child);
    if (kind !== null) return kind;
  }
  return null;
}

const names: Partial<Record<string, string>> = { h1: "heading", h2: "heading", h3: "heading", h4: "heading", h5: "heading", h6: "heading", ul: "list", ol: "list" };

/** Nothing of it is drawn: spaces, or a comment that says where what follows comes from. */
function empty(node: Root | Child): boolean {
  if (node.type === "text") return node.value.trim() === "";
  if (node.type === "element" && ["img", "hr", "input"].includes(node.tagName)) return false;
  return !("children" in node) || node.children.every(empty);
}

/** Puts each block of the document in a <section> that names its lines (data-from, data-to), what it is (data-what),
 * and the last line before the next one's (data-end). HTML written in a block is drawn, cleaned of what could run, and
 * closed within it. */
export function blocks() {
  return (tree: Root, file: File): void => {
    const sections: Extract<Child, { type: "element" }>[] = [];
    for (const child of tree.children) {
      const { position } = child;
      if (position === undefined) continue;
      const clean = sanitize(raw({ type: "root", children: [child] }, file));
      if (empty(clean)) continue;
      const inside = clean.children.filter((node) => node.type !== "doctype");
      const properties = { dataFrom: position.start.line, dataTo: position.end.line, dataWhat: kindOf(clean) ?? (child.type === "element" ? names[child.tagName] : undefined) ?? "paragraph", dataEnd: 0 };
      sections.push({ type: "element", tagName: "section", properties, children: inside });
    }
    sections.forEach((section, i) => {
      const next = sections[i + 1]?.properties.dataFrom;
      section.properties.dataEnd = typeof next === "number" ? next - 1 : Number.MAX_SAFE_INTEGER;
    });
    if (sections[0] !== undefined) sections[0].properties.dataStart = 1;
    tree.children = sections;
  };
}
