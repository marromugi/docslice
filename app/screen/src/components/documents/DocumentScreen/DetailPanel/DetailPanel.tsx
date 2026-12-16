import { useState } from "react";
import { Note } from "@/components/ui/Note";
import { Tabs } from "@/components/ui/Tabs";
import { DoubtList } from "./DoubtList";
import { NoteList } from "./NoteList";
import { ProgressTimeline } from "./ProgressTimeline";
import type { DetailPanelProps } from "./type";

type Tab = "progress" | "doubts" | "notes";

/** The panel under the page: the document's progress, the page's doubts to answer, and what the draft
 * holds. */
export function DetailPanel({ progress, doubts, page, areas, drafts, onAnswer, onRemove }: DetailPanelProps) {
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
        <div className="px-4 py-3">
          <NoteList items={drafts.items} disabled={!drafts.ready} onRemove={onRemove} />
        </div>
      ) : null}
    </Tabs>
  );
}
