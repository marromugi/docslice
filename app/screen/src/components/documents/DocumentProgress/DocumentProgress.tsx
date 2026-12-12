import { clsx } from "clsx";
import { useProgress } from "@/hooks/documents/useProgress";
import { progressFailureMessage } from "@/lib/documents/progressFailureMessage";
import type { DocumentProgressProps } from "./type";

/** Where the document's slicing stands, kept current while it is on screen: its newest run's command and state. */
export function DocumentProgress({ id }: DocumentProgressProps) {
  const state = useProgress(id);
  switch (state.status) {
    case "loading":
      return <span className="text-muted">Checking…</span>;
    case "failed":
      return <span className="text-error">{progressFailureMessage(state.failure)}</span>;
    case "loaded":
      break;
    default: {
      const unknown: never = state;
      throw new Error(`no view for progress state ${JSON.stringify(unknown)}`);
    }
  }
  const { progress } = state;
  switch (progress.state) {
    case "none":
      return <span className="text-muted">Not started</span>;
    case "running":
      return (
        <div className="flex flex-col gap-0.5">
          <span>
            Running {progress.cmd}
            {progress.pages === null || progress.pages.length === 0 ? null : `: ${String(progress.pagesDone.length)} of ${String(progress.pages.length)} pages done`}
          </span>
          <span className="text-muted">Last update {progress.lastAt.toLocaleString()}</span>
        </div>
      );
    case "done":
      return (
        <div className="flex flex-col gap-0.5">
          <span>Done: {progress.cmd}</span>
          <span className="text-muted">Finished {progress.endedAt.toLocaleString()}</span>
        </div>
      );
    case "failed":
      return (
        <div className="flex flex-col gap-0.5">
          <span
            className={clsx(
              // color
              "text-error",
              // wrapping
              "wrap-anywhere whitespace-pre-wrap",
            )}
          >
            Failed in {progress.cmd}: {progress.error}
          </span>
          <span className="text-muted">Stopped {progress.endedAt.toLocaleString()}</span>
        </div>
      );
    default: {
      const unknown: never = progress;
      throw new Error(`no view for progress ${JSON.stringify(unknown)}`);
    }
  }
}
