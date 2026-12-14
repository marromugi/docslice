import { StateBadge } from "@/components/documents/StateBadge";
import { useProgress } from "@/hooks/documents/useProgress";
import { ProgressDetail } from "./ProgressDetail";
import type { DocumentProgressProps } from "./type";

/** Where the document's slicing stands, kept current while it is on screen: its newest run's command and state in a
 * pill, with when the run last wrote, or why it or the read failed, below. */
export function DocumentProgress({ id }: DocumentProgressProps) {
  const state = useProgress(id);
  return (
    <div className="flex flex-col items-start gap-1">
      <StateBadge progress={state} />
      <ProgressDetail state={state} />
    </div>
  );
}
