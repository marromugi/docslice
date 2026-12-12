import { useState } from "react";
import { Note } from "@/components/ui/Note";
import { Tabs } from "@/components/ui/Tabs";
import { DoubtList } from "./DoubtList";
import { NoteForm } from "./NoteForm";
import { NoteList } from "./NoteList";
import { ProgressTimeline } from "./ProgressTimeline";
import type { DetailPanelProps } from "./type";

type Tab = "progress" | "doubts" | "notes";

/** The panel under the page: the document's progress, the page's doubts to answer, and the draft with a note to
 * write on the selected area. */
export function DetailPanel({ progress, doubts, page, areas, selected, drafts, onAnswer, onNote, onRemove }: DetailPanelProps) {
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
      {tab !== "progress" && drafts.failed ? (
        <Note tone="error" className="px-4 pt-3 text-[13px]">
          The draft of feedback couldn&apos;t be read, so answers and notes can&apos;t be written here. Check that docslice-app is still running, then reload.
        </Note>
      ) : null}
      {tab !== "progress" && drafts.saveProblem !== null ? (
        <Note tone="error" role="alert" className="px-4 pt-3 text-[13px]">
          {drafts.saveProblem}
        </Note>
      ) : null}
      {tab === "doubts" ? (
        <DoubtList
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
        <div className="flex gap-4 px-4 py-3">
          <div className="min-w-0 flex-1">
            <NoteList items={drafts.items} disabled={!drafts.ready} onRemove={onRemove} />
          </div>
          <div className="w-[360px] shrink-0">
            {drafts.loaded ? (
              <NoteForm
                key={`${String(page)} ${String(selected?.area.n)}`}
                page={page}
                selected={selected}
                notes={drafts.onAreas}
                disabled={!drafts.ready}
                onNote={onNote}
              />
            ) : null}
          </div>
        </div>
      ) : null}
    </Tabs>
  );
}
