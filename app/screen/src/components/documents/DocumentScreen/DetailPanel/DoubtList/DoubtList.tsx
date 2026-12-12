import { Note } from "@/components/ui/Note";
import { DoubtCard } from "./DoubtCard";
import type { DoubtListProps } from "./type";

/** The page's doubts, to read. Answering them comes later. */
export function DoubtList({ doubts, onSelectArea }: DoubtListProps) {
  if (doubts === null) return <Note className="px-4 py-3 text-[13px]">The page&apos;s doubts show here once it is built.</Note>;
  if (doubts.length === 0) return <Note className="px-4 py-3 text-[13px]">build has no doubts about this page.</Note>;
  return (
    <div className="flex flex-col gap-2 px-4 py-3">
      <Note className="text-xs">Answering doubts here comes in a later version.</Note>
      {doubts.map((doubt) => (
        <DoubtCard key={doubt.id} doubt={doubt} onSelectArea={onSelectArea} />
      ))}
    </div>
  );
}
