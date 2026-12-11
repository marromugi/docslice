import { progressFailureMessage } from "./progressFailureMessage";
import type { DocumentProgressProps } from "./type";
import { useProgress } from "./useProgress";

/** Where the document's slicing stands, kept current while it is on screen: its newest run's command and state. */
export function DocumentProgress({ id }: DocumentProgressProps) {
  const state = useProgress(id);
  switch (state.status) {
    case "loading":
      return <span className="note">Checking…</span>;
    case "failed":
      return <span className="note error">{progressFailureMessage(state.failure)}</span>;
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
      return <span className="note">Not started</span>;
    case "running":
      return (
        <div className="progress">
          <span>
            Running {progress.cmd}
            {progress.pages === null || progress.pages.length === 0 ? null : `: ${String(progress.pagesDone.length)} of ${String(progress.pages.length)} pages done`}
          </span>
          <span className="note">Last update {progress.lastAt.toLocaleString()}</span>
        </div>
      );
    case "done":
      return (
        <div className="progress">
          <span>Done: {progress.cmd}</span>
          <span className="note">Finished {progress.endedAt.toLocaleString()}</span>
        </div>
      );
    case "failed":
      return (
        <div className="progress">
          <span className="error">
            Failed in {progress.cmd}: {progress.error}
          </span>
          <span className="note">Stopped {progress.endedAt.toLocaleString()}</span>
        </div>
      );
    default: {
      const unknown: never = progress;
      throw new Error(`no view for progress ${JSON.stringify(unknown)}`);
    }
  }
}
