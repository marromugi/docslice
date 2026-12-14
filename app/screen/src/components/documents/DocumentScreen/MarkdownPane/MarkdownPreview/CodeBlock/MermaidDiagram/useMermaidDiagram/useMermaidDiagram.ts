import { useCallback, useEffect, useState } from "react";
import type { Drawing } from "./drawMermaid";
import type { UseMermaidDiagram } from "./type";

/** Draws the diagram once it is on screen, loading mermaid, which is large, only then. `show` is the ref of the element the
 * drawing is shown in: it is put in that element's shadow root, so the page's styles and the drawing's don't mix. */
export function useMermaidDiagram(source: string): UseMermaidDiagram {
  const [got, setGot] = useState<{ source: string; drawing: Drawing } | null>(null);
  useEffect(() => {
    let current = true;
    import("./drawMermaid")
      .then(
        ({ drawMermaid }) => drawMermaid(source),
        (): Drawing => ({ ok: false, reason: "the part of this page that draws diagrams couldn't be loaded. Reload the page" }),
      )
      .then(
        (drawing) => {
          if (current) setGot({ source, drawing });
        },
        (error: unknown) => {
          if (!current) return;
          // Thrown from the updater so it surfaces at render, where the error boundary shows it.
          setGot(() => {
            throw new Error("drawing a Mermaid diagram failed in a way drawMermaid does not return", { cause: error });
          });
        },
      );
    return () => {
      current = false;
    };
  }, [source]);
  const drawing = got?.source === source ? got.drawing : null;
  const show = useCallback(
    (host: HTMLElement | null) => {
      if (host === null || drawing?.ok !== true) return;
      const root = host.shadowRoot ?? host.attachShadow({ mode: "open" });
      root.adoptedStyleSheets = [drawing.sheet];
      root.replaceChildren(drawing.svg);
    },
    [drawing],
  );
  if (drawing === null) return { state: { status: "drawing" }, show };
  if (!drawing.ok) return { state: { status: "failed", reason: drawing.reason }, show };
  const { size } = drawing;
  return { state: size === null ? { status: "sizeless" } : { status: "drawn", drawn: { ...drawing, size } }, show };
}
