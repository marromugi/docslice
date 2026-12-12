import { Note } from "@/components/ui/Note";
import { DoubtCard } from "./DoubtCard";
import type { DoubtListProps } from "./type";

/** The page's doubts, each to answer or write beside. */
export function DoubtList({ doubts, page, areas, drafts, disabled, onAnswer, onRemove }: DoubtListProps) {
  if (doubts === null) return <Note className="px-4 py-3 text-[13px]">The page&apos;s doubts show here once it is built.</Note>;
  if (doubts.length === 0) return <Note className="px-4 py-3 text-[13px]">build has no doubts about this page.</Note>;
  return (
    <div className="grid grid-cols-[repeat(auto-fill,minmax(300px,1fr))] gap-3 px-4 py-3">
      {doubts.map((doubt) => {
        const kept = drafts.get(doubt.id);
        return (
          <DoubtCard
            key={`${String(page)} ${doubt.id}`}
            doubt={doubt}
            page={page}
            areas={areas}
            draft={kept?.reply}
            disabled={disabled}
            onAnswer={onAnswer}
            onRemove={() => {
              if (kept !== undefined) onRemove({ replyId: kept.id });
            }}
          />
        );
      })}
    </div>
  );
}
