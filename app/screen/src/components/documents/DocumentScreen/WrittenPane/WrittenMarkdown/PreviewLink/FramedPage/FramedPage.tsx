import { useState } from "react";
import { useMenu } from "../../../useMenu";
import { blockSelector } from "@/lib/documents/chosenWords";
import type { FramedPageProps } from "./type";

/** The words under a right click in a framed page: those chosen, or else those of the one thing clicked. */
function wordsAt(view: Window, target: EventTarget | null): string {
  const chosen = view.getSelection()?.toString().trim() ?? "";
  if (chosen !== "" || target === null || !("closest" in target)) return chosen;
  const element = target as Element;
  const thing = element.closest("[data-at]") ?? (element.childElementCount === 0 ? element : null);
  return thing?.textContent.trim() ?? "";
}

/** An HTML file of the page's folder, drawn small enough to see its whole width. Nothing in it runs: the app serves it
 * so, and the frame allows no scripts. */
export function FramedPage({ url, title }: FramedPageProps) {
  const { openAt } = useMenu();
  const [size, setSize] = useState<{ width: number; height: number; scale: number } | null>(null);
  return (
    <span className="block overflow-hidden" style={size === null ? undefined : { height: size.height * size.scale }}>
      <iframe
        src={url}
        title={title}
        // To measure it, and to hear a right click in it.
        sandbox="allow-same-origin"
        onLoad={(event) => {
          const frame = event.currentTarget;
          const page = frame.contentDocument;
          const view = frame.contentWindow;
          const room = frame.parentElement?.clientWidth ?? 0;
          if (page === null || view === null || room === 0) return;
          const { scrollWidth: width, scrollHeight: height } = page.documentElement;
          const scale = Math.min(1, room / width);
          setSize({ width, height, scale });
          page.addEventListener("contextmenu", (click) => {
            const block = frame.closest<HTMLElement>(blockSelector);
            if (block === null) return;
            click.preventDefault();
            const at = frame.getBoundingClientRect();
            openAt(block, at.left + click.clientX * scale, at.top + click.clientY * scale, wordsAt(view, click.target));
          });
        }}
        className="block origin-top-left border border-line bg-white"
        style={size === null ? { width: "100%" } : { width: size.width, height: size.height, maxWidth: "none", transform: `scale(${String(size.scale)})` }}
      />
    </span>
  );
}
