import { clsx } from "clsx";
import { Note } from "@/components/ui/Note";
import { Pill } from "@/components/ui/Pill";
import { progressFailureMessage } from "@/lib/documents/progressFailureMessage";
import { runTone } from "@/lib/documents/runTone";
import type { ProgressTimelineProps } from "./type";

/** Every command run on the document, newest first: its state, how many pages it has done, when, and why it failed. */
export function ProgressTimeline({ progress }: ProgressTimelineProps) {
  if (progress.status === "loading") return <Note className="px-4 py-3 text-[13px]">Checking…</Note>;
  if (progress.status === "failed") {
    return (
      <Note tone="error" className="px-4 py-3 text-[13px]">
        {progressFailureMessage(progress.failure)}
      </Note>
    );
  }
  const { runs } = progress.progress;
  if (runs.length === 0) return <Note className="px-4 py-3 text-[13px]">Nothing has run on this document yet. Slice it in Claude Code to begin.</Note>;
  return (
    <ol className="px-4 py-1">
      {runs.map((run) => (
        <li
          key={run.id}
          className={clsx(
            // layout
            "grid grid-cols-[5.5rem_7rem_minmax(0,1fr)] items-baseline gap-x-3",
            // spacing
            "py-1.5",
            // shape
            "border-b border-line last:border-b-0",
            // typography
            "text-[13px]",
          )}
        >
          <Pill tone={runTone(run.state)} className="justify-self-start">
            {run.state}
          </Pill>
          <span className="font-mono text-xs">{run.cmd}</span>
          <span className="min-w-0">
            <span className="text-muted">
              {run.pages === null ? null : `${String(run.pagesDone.length)} of ${String(run.pages.length)} pages · `}
              {run.endedAt === null ? `started ${run.startedAt.toLocaleString()}, last heard ${run.lastAt.toLocaleTimeString()}` : `ended ${run.endedAt.toLocaleString()}`}
            </span>
            {run.error === null ? null : <span className="block text-error wrap-anywhere whitespace-pre-wrap">{run.error}</span>}
          </span>
        </li>
      ))}
    </ol>
  );
}
