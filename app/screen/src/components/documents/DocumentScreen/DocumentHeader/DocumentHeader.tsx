import { clsx } from "clsx";
import { StateBadge } from "@/components/documents/StateBadge";
import { Breadcrumbs } from "@/components/ui/Breadcrumbs";
import { Button } from "@/components/ui/Button";
import { SentLine } from "./SentLine";
import type { DocumentHeaderProps } from "./type";

/** The detail screen's top bar: the trail back to the list through the document's folder, the document's name, where
 * it stands, and sending the comments written, with what came of that below. */
export function DocumentHeader({ name, progress, trail, sending, command }: DocumentHeaderProps) {
  const drafts = progress.status === "loaded" ? progress.progress.drafts : 0;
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
      <Button type="button" tone="accent" className="ml-auto shrink-0" disabled={sending.busy || drafts === 0} onClick={sending.send}>
        {sending.busy ? "Sending…" : drafts === 0 ? "Send feedback" : `Send feedback (${String(drafts)})`}
      </Button>
      {sending.sent === null && sending.problem === null ? null : <SentLine sending={sending} command={command} />}
    </header>
  );
}
