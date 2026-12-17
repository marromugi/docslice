import { StateBadge } from "@/components/documents/StateBadge";
import { progressFailureMessage } from "@/lib/documents/progressFailureMessage";
import type { DocumentProgressProps } from "./type";

/** Where the document stands, with why it can't be told below. */
export function DocumentProgress({ state }: DocumentProgressProps) {
  return (
    <div className="flex flex-col items-start gap-1">
      <StateBadge progress={state} />
      {state.status === "failed" ? <span className="text-error">{progressFailureMessage(state.failure)}</span> : null}
    </div>
  );
}
