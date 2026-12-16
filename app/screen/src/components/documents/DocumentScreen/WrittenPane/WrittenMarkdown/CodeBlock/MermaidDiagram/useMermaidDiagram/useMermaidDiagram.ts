import { useCallback, useEffect, useState } from "react";
import type { Drawing } from "./drawMermaid";
import type { UseMermaidDiagram } from "./type";

/** Draws the diagram once it is on screen, loading mermaid, which is large, only then. `show` is the ref of the element the
 * drawing is shown in: it is put there as it is, so its words can be chosen like the document's; its styles name it by its id. */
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
      const { sheet, svg } = drawing;
      document.adoptedStyleSheets = [...document.adoptedStyleSheets, sheet];
      host.replaceChildren(svg);
      return () => {
        document.adoptedStyleSheets = document.adoptedStyleSheets.filter((one) => one !== sheet);
      };
    },
    [drawing],
  );
  if (drawing === null) return { state: { status: "drawing" }, show };
  if (!drawing.ok) return { state: { status: "failed", reason: drawing.reason }, show };
  const { size } = drawing;
  return { state: size === null ? { status: "sizeless" } : { status: "drawn", drawn: { ...drawing, size } }, show };
}
