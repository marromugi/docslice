import { useState } from "react";
import { Note } from "@/components/ui/Note";
import { Tabs } from "@/components/ui/Tabs";
import { DoubtList } from "./DoubtList";
import { ProgressTimeline } from "./ProgressTimeline";
import type { DetailPanelProps } from "./type";

type Tab = "progress" | "doubts" | "notes";

/** The panel under the page: the document's progress, the page's doubts, and notes on its areas. */
export function DetailPanel({ progress, doubts, onSelectArea }: DetailPanelProps) {
  const [tab, setTab] = useState<Tab>("progress");
  return (
    <Tabs
      aria-label="Details"
      className="h-full border-t border-line"
      tabs={[
        { value: "progress", label: "Progress" },
        { value: "doubts", label: "Doubts", count: doubts?.length },
        { value: "notes", label: "Notes" },
      ]}
      value={tab}
      onChange={setTab}
    >
      {tab === "progress" ? <ProgressTimeline progress={progress} /> : null}
      {tab === "doubts" ? <DoubtList doubts={doubts} onSelectArea={onSelectArea} /> : null}
      {tab === "notes" ? <Note className="px-4 py-3 text-[13px]">Notes on areas come in a later version.</Note> : null}
    </Tabs>
  );
}
