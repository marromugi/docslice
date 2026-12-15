import { clsx } from "clsx";
import { StateBadge } from "@/components/documents/StateBadge";
import { Breadcrumbs } from "@/components/ui/Breadcrumbs";
import { Button } from "@/components/ui/Button";
import { SentLine } from "./SentLine";
import type { DocumentHeaderProps } from "./type";

/** The detail screen's top bar: the trail back to the list through the document's folder, the document's name, where its slicing stands, and sending the
 * draft of feedback, with what the send gave to paste below it. */
export function DocumentHeader({ name, progress, trail, drafts, canSend, sending, onSend, sent, sendProblem, onClose }: DocumentHeaderProps) {
  return (
    <header
      className={clsx(
        // layout: on a phone what doesn't fit wraps onto the next line
        "relative flex h-full flex-wrap items-center gap-x-3 gap-y-1.5 md:flex-nowrap",
        // spacing
        "px-4 py-2 md:py-0",
        // shape
        "border-b border-line",
      )}
    >
      <Breadcrumbs trail={trail} current={name} heading className="shrink" />
      <StateBadge progress={progress} />
      <Button tone="accent" className="ml-auto shrink-0" disabled={!canSend} onClick={onSend}>
        {sending ? "Sending…" : `Send feedback (${String(drafts)})`}
      </Button>
      {sent === null && sendProblem === null ? null : <SentLine sent={sent} problem={sendProblem} onClose={onClose} />}
    </header>
  );
}
