import mermaid from "mermaid";
import { narrowest } from "./narrowest";
import { reasonOf } from "./reasonOf";
import { svgParts } from "./svgParts";
import type { Drawing } from "./type";
import { viewBoxSize } from "./viewBoxSize";

mermaid.initialize({
  startOnLoad: false,
  // Unsafe HTML in labels is removed and click callbacks are refused; safe HTML, links included, stays.
  securityLevel: "strict",
  // A diagram that can't be drawn throws instead of leaving mermaid's own error picture on the page.
  suppressErrorRendering: true,
  theme: "neutral",
  // The page's own font: mermaid measures labels on the page, where the policy refuses its styles, so the font they
  // are measured in has to be the one they are shown in.
  fontFamily: getComputedStyle(document.documentElement).getPropertyValue("--font-sans"),
});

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
  parts.svg.style.minWidth = narrowest(parts.svg.style.maxWidth);
  const sheet = new CSSStyleSheet();
  sheet.replaceSync(parts.css);
  return { ok: true, svg: parts.svg, sheet, size: viewBoxSize(parts.svg) };
}
