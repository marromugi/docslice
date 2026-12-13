import { clsx } from "clsx";
import { progressFailureMessage } from "@/lib/documents/progressFailureMessage";
import type { ProgressDetailProps } from "./type";

/** What the pill above leaves out: when the newest run last wrote, or why it or the read of it failed. */
export function ProgressDetail({ state }: ProgressDetailProps) {
  switch (state.status) {
    case "loading":
      return null;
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
      return null;
    case "running":
      return <span className="text-muted">Last update {progress.lastAt.toLocaleString()}</span>;
    case "done":
      return <span className="text-muted">Finished {progress.endedAt.toLocaleString()}</span>;
    case "failed":
      return (
        <>
          <span
            className={clsx(
              // color
              "text-error",
              // wrapping
              "wrap-anywhere whitespace-pre-wrap",
            )}
          >
            {progress.error}
          </span>
          <span className="text-muted">Stopped {progress.endedAt.toLocaleString()}</span>
        </>
      );
    default: {
      const unknown: never = progress;
      throw new Error(`no view for progress ${JSON.stringify(unknown)}`);
    }
  }
}
