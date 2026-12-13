import { clsx } from "clsx";
import { StateBadge } from "@/components/documents/StateBadge";
import { Button } from "@/components/ui/Button";
import { SentLine } from "./SentLine";
import type { DocumentHeaderProps } from "./type";

/** The detail screen's top bar: back to the list, the document's name, where its slicing stands, and sending the
 * draft of feedback, with what the send gave to paste below it. */
export function DocumentHeader({ name, progress, back, drafts, canSend, sending, onSend, sent, sendProblem, onClose }: DocumentHeaderProps) {
  return (
    <header
      className={clsx(
        // layout: on a phone the name and the send button wrap onto lines of their own
        "relative flex h-full flex-wrap items-center gap-x-3 gap-y-1.5 md:flex-nowrap",
        // spacing
        "px-4 py-2 md:py-0",
        // shape
        "border-b border-line",
      )}
    >
      <a {...back} className="shrink-0 text-[13px] text-accent hover:underline">
        ← Documents
      </a>
      <span aria-hidden="true" className="h-5 w-px shrink-0 bg-line" />
      <h1 className="min-w-0 truncate text-[15px] font-semibold">{name ?? "…"}</h1>
      <StateBadge progress={progress} />
      <Button tone="accent" className="ml-auto shrink-0" disabled={!canSend} onClick={onSend}>
        {sending ? "Sending…" : `Send feedback (${String(drafts)})`}
      </Button>
      {sent === null && sendProblem === null ? null : <SentLine sent={sent} problem={sendProblem} onClose={onClose} />}
    </header>
  );
}
