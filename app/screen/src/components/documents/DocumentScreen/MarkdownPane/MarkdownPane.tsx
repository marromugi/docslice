import { clsx } from "clsx";
import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { Note } from "@/components/ui/Note";
import { Pill } from "@/components/ui/Pill";
import { SegmentedControl } from "@/components/ui/SegmentedControl";
import { linesName } from "@/lib/documents/linesName";
import { LineCommentBar } from "./LineCommentBar";
import { MarkdownPreview } from "./MarkdownPreview";
import { MarkdownSource } from "./MarkdownSource";
import { MissingTexts } from "./MissingTexts";
import type { MarkdownPaneProps } from "./type";
import { useLineComments } from "./useLineComments";
import { useMarkdownEdit } from "./useMarkdownEdit";

const views = [
  { value: "source", label: "Source" },
  { value: "preview", label: "Preview" },
] as const;

/** The page's Markdown, as its source with lines to choose and comment on, or as it reads, a box
 * to edit it in, and which of the file's texts it lacks. */
export function MarkdownPane({ n, page, files, drafts, onSave, onSayOfLines }: MarkdownPaneProps) {
  const [view, setView] = useState<(typeof views)[number]["value"]>("source");
  const read = page.status === "loaded" ? page.value : undefined;
  const { edit, begin, write, cancel, save } = useMarkdownEdit(n, read, onSave);
  const markdown = read?.markdown;
  const comments = useLineComments({ n, markdown: markdown ?? null, ready: drafts.ready, drafted: drafts.lines, onSay: onSayOfLines });
  const commenting = edit === null && view === "source" && markdown !== null && markdown !== undefined;
  const { chosen } = comments;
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
        <div className="flex items-center gap-2">
          <h2 className="text-[13px] font-semibold">page.md</h2>
          {read?.handEdited === true ? <Pill tone="accent">Edited</Pill> : null}
        </div>
        {edit === null ? (
          <div className="flex items-center gap-2">
            {begin === null ? null : (
              <Button type="button" tone="outline" onClick={begin}>
                Edit
              </Button>
            )}
            <SegmentedControl aria-label="Show page.md as" options={views} value={view} onChange={setView} />
          </div>
        ) : (
          <div className="flex items-center gap-2">
            <Button type="button" tone="outline" disabled={edit.saving} onClick={cancel}>
              Cancel
            </Button>
            <Button type="button" tone="accent" disabled={edit.saving} onClick={save}>
              {edit.saving ? "Saving…" : "Save"}
            </Button>
          </div>
        )}
      </div>
      {read === undefined || read.textCheck === null ? null : <MissingTexts check={read.textCheck} />}
      {edit === null || edit.problem === null ? null : (
        <Note role="alert" tone="error" className="shrink-0 px-4 py-1.5 text-xs">
          {edit.problem}
        </Note>
      )}
      {drafts.linesSaveProblem === null ? null : (
        <Note role="alert" tone="error" className="shrink-0 px-4 py-1.5 text-xs">
          {drafts.linesSaveProblem}
        </Note>
      )}
      {commenting && comments.changed.length > 0 ? (
        <div className="flex max-h-24 shrink-0 flex-wrap items-center gap-2 overflow-auto bg-ground px-4 py-1.5 text-xs text-muted">
          page.md has changed since these comments were written:
          {comments.changed.map((piece) => (
            <Button
              key={`${String(piece.from)}-${String(piece.to)} ${piece.text}`}
              type="button"
              tone="outline"
              className="text-xs/4"
              onClick={() => {
                comments.open(piece);
              }}
            >
              Comment on {linesName(piece)}
            </Button>
          ))}
        </div>
      ) : null}
      {edit === null ? null : (
        <textarea
          aria-label="page.md"
          className="min-h-0 flex-1 resize-none px-4 py-2 font-mono text-xs/5 focus:outline-none disabled:bg-ground"
          spellCheck={false}
          value={edit.text}
          disabled={edit.saving}
          onChange={(event) => {
            write(event.target.value);
          }}
        />
      )}
      <div hidden={edit !== null} className="min-h-0 flex-1 overflow-auto">
        {markdown === null ? <Note className="p-4 text-[13px]">This page has no page.md yet.</Note> : null}
        {markdown !== null && markdown !== undefined && view === "source" ? (
          <MarkdownSource
            lines={comments.lines}
            disabled={!drafts.loaded}
            choose={comments.choose}
            extend={comments.extend}
            press={comments.press}
            moveOnto={comments.moveOnto}
          />
        ) : null}
        {markdown !== null && markdown !== undefined && view === "preview" ? <MarkdownPreview markdown={markdown} files={files} /> : null}
      </div>
      {commenting && chosen !== null ? (
        <LineCommentBar key={`${String(chosen.piece.from)}-${String(chosen.piece.to)}-${String(chosen.begun)}`} chosen={chosen} disabled={!drafts.ready} />
      ) : null}
    </section>
  );
}
