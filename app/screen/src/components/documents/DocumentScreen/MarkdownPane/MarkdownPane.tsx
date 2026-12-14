import { clsx } from "clsx";
import { useState } from "react";
import { Note } from "@/components/ui/Note";
import { SegmentedControl } from "@/components/ui/SegmentedControl";
import { MarkdownPreview } from "./MarkdownPreview";
import { MarkdownSource } from "./MarkdownSource";
import type { MarkdownPaneProps } from "./type";

const views = [
  { value: "source", label: "Source" },
  { value: "preview", label: "Preview" },
] as const;

/** The page's Markdown, as its source with the selected area's lines marked, or as it reads. */
export function MarkdownPane({ page, lines, files }: MarkdownPaneProps) {
  const [view, setView] = useState<(typeof views)[number]["value"]>("source");
  const markdown = page.status === "loaded" ? page.value.markdown : undefined;
  return (
    <section
      aria-label="Markdown"
      className={clsx(
        // layout
        "flex h-full flex-col",
        // shape: a line above it where it sits under the page, beside it from lg
        "border-t border-line lg:border-t-0 lg:border-l",
      )}
    >
      <div
        className={clsx(
          // layout
          "flex h-10 shrink-0 items-center justify-between",
          // spacing
          "px-4",
          // shape
          "border-b border-line",
        )}
      >
        <h2 className="text-[13px] font-semibold">page.md</h2>
        <SegmentedControl aria-label="Show page.md as" options={views} value={view} onChange={setView} />
      </div>
      {lines.state === "lines" ? (
        <p className="shrink-0 bg-selected px-4 py-1.5 text-xs text-accent">
          Area {lines.area}: lines {lines.lines[0]}–{lines.lines[1]}
        </p>
      ) : null}
      {lines.state === "notWritten" ? <p className="shrink-0 bg-ground px-4 py-1.5 text-xs text-muted">Nothing in page.md was written from area {lines.area}.</p> : null}
      {lines.state === "notKept" ? (
        <p className="shrink-0 bg-ground px-4 py-1.5 text-xs text-muted">This page was built before build kept each area&apos;s lines. Build it again to see them.</p>
      ) : null}
      <div className="min-h-0 flex-1 overflow-auto">
        {markdown === null ? <Note className="p-4 text-[13px]">This page has no page.md yet.</Note> : null}
        {markdown !== null && markdown !== undefined && view === "source" ? <MarkdownSource markdown={markdown} lines={lines.state === "lines" ? lines.lines : null} /> : null}
        {markdown !== null && markdown !== undefined && view === "preview" ? <MarkdownPreview markdown={markdown} files={files} /> : null}
      </div>
    </section>
  );
}
