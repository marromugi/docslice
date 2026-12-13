import mermaid from "mermaid";
import { svgParts } from "./svgParts";
import type { Drawing } from "./type";

mermaid.initialize({
  startOnLoad: false,
  // Labels are cleaned of HTML and scripts, and click handlers are refused.
  securityLevel: "strict",
  // A diagram that can't be drawn throws instead of leaving mermaid's own error picture on the page.
  suppressErrorRendering: true,
  theme: "neutral",
  // The page's own font: mermaid measures labels on the page, where the policy refuses its styles, so the font they
  // are measured in has to be the one they are shown in.
  fontFamily: getComputedStyle(document.documentElement).getPropertyValue("--font-sans"),
});

/** The narrowest a diagram is shrunk to fit the pane; narrower panes scroll it sideways, so its words stay readable. */
const narrowest = "40rem";

let drawn = 0;

/** Draws a Mermaid diagram, or says in a line why it can't be drawn. */
export async function drawMermaid(source: string): Promise<Drawing> {
  drawn += 1;
  let svg: string;
  try {
    ({ svg } = await mermaid.render(`docslice-mermaid-${String(drawn)}`, source));
  } catch (error) {
    // Everything mermaid throws, a typo in the diagram or one its layout can't place, is a diagram it can't draw.
    return { ok: false, reason: reasonOf(error) };
  }
  const parts = svgParts(svg, document);
  // mermaid sets max-width to the diagram's own width; one narrower than `narrowest` keeps its own.
  parts.svg.style.minWidth = parts.svg.style.maxWidth === "" ? narrowest : `min(${parts.svg.style.maxWidth}, ${narrowest})`;
  const sheet = new CSSStyleSheet();
  sheet.replaceSync(parts.css);
  return { ok: true, svg: parts.svg, sheet };
}

/** The first line of what mermaid said, which names the line of the diagram it stopped at. */
function reasonOf(error: unknown): string {
  const said = error instanceof Error ? error.message : String(error);
  return (said.split("\n")[0] ?? "").replace(/:\s*$/, "") || "mermaid gave no reason";
}
