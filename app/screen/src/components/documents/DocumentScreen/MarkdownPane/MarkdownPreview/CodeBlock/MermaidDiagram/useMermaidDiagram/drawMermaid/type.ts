/** A Mermaid diagram drawn, with the styles it needs, or why it couldn't be. */
export type Drawing = { ok: true; svg: SVGSVGElement; sheet: CSSStyleSheet } | { ok: false; reason: string };
