import { useState } from "react";
import { Note } from "@/components/ui/Note";
import { Tabs } from "@/components/ui/Tabs";
import { AreaNote } from "./AreaNote";
import { DoubtList } from "./DoubtList";
import { NoteForm } from "./NoteForm";
import { NoteList } from "./NoteList";
import { ProgressTimeline } from "./ProgressTimeline";
import type { DetailPanelProps } from "./type";

type Tab = "progress" | "doubts" | "notes";

/** The panel under the page: the document's progress, the page's doubts to answer, and the draft with notes to write
 * on the selected area and on the page. */
export function DetailPanel({ progress, doubts, page, areas, selected, boxes, drafts, onAnswer, onNote, onNotePage, onOrder, onRemove }: DetailPanelProps) {
  const [tab, setTab] = useState<Tab>("progress");
  return (
    <Tabs
      aria-label="Details"
      className="h-full border-t border-line"
      tabs={[
        { value: "progress", label: "Progress" },
        { value: "doubts", label: "Doubts", count: doubts?.length },
        { value: "notes", label: "Notes", count: drafts.items.length },
      ]}
      value={tab}
      onChange={setTab}
    >
      {tab === "progress" ? <ProgressTimeline progress={progress} /> : null}
      {tab !== "progress" && drafts.readProblem !== null ? (
        <Note tone="error" className="sticky top-0 z-10 bg-white px-4 py-3 text-[13px]">
          The draft of feedback couldn&apos;t be read, so answers and notes can&apos;t be written here. {drafts.readProblem}
        </Note>
      ) : null}
      {tab !== "progress" && drafts.saveProblem !== null ? (
        <Note tone="error" role="alert" className="sticky top-0 z-10 bg-white px-4 py-3 text-[13px]">
          {drafts.saveProblem}
        </Note>
      ) : null}
      {tab === "doubts" ? (
        <DoubtList
          key={String(drafts.loaded)}
          doubts={doubts}
          page={page}
          areas={areas}
          drafts={drafts.onDoubts}
          disabled={!drafts.ready}
          onAnswer={onAnswer}
          onRemove={onRemove}
        />
      ) : null}
      {tab === "notes" ? (
        <div className="@container">
          <div className="flex flex-col gap-4 px-4 py-3 @2xl:flex-row">
            <div className="min-w-0 flex-1">
              <NoteList items={drafts.items} disabled={!drafts.ready} onRemove={onRemove} />
            </div>
            <div className="flex shrink-0 flex-col gap-4 @2xl:w-[360px]">
              {drafts.loaded ? (
                <AreaNote
                  key={`${String(page)} ${String(selected?.area.n)}`}
                  page={page}
                  selected={selected}
                  notes={drafts.onAreas}
                  disabled={!drafts.ready}
                  onNote={onNote}
                />
              ) : null}
              {drafts.onPage === null ? null : (
                <>
                  <NoteForm
                    key={`${String(page)} ${drafts.onPage.said}`}
                    label={`Note on p${String(page)} as a whole`}
                    placeholder="For example: the two tables are one"
                    kept={drafts.onPage.said}
                    add="Add the page's note"
                    change="Change the page's note"
                    disabled={!drafts.ready}
                    onNote={onNotePage}
                  />
                  <label className="flex items-center gap-1.5 text-xs text-muted">
                    <input
                      type="checkbox"
                      checked={drafts.onPage.ordered}
                      disabled={!drafts.ready || boxes < 2}
                      onChange={(event) => {
                        onOrder(event.target.checked);
                      }}
                    />
                    Read p{page} in the order of its boxes (A, B, C…){boxes < 2 ? ": needs two boxes or more" : ""}
                  </label>
                </>
              )}
            </div>
          </div>
        </div>
      ) : null}
    </Tabs>
  );
}
