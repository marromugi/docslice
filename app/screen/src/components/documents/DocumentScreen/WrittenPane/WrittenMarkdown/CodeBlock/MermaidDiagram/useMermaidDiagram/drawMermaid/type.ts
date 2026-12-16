/** A diagram's own size, in the units of its viewBox. */
export type Size = { width: number; height: number };

/** A drawn diagram that has a size: its <svg> and the styles it needs. */
export type Drawn = { svg: SVGSVGElement; sheet: CSSStyleSheet; size: Size };

/** A Mermaid diagram drawn, with no size when mermaid gave it no viewBox (as it does `info`), or why it couldn't be. */
export type Drawing = { ok: true; svg: SVGSVGElement; sheet: CSSStyleSheet; size: Size | null } | { ok: false; reason: string };
