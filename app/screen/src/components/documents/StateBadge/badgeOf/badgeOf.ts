import type { PillProps } from "@/components/ui/Pill";
import type { ProgressState } from "@/hooks/documents/useProgress";
import { runTone } from "@/lib/documents/runTone";

/** The pill that tells where a document's slicing stands: its newest run, and how far a running one has got. */
export function badgeOf(state: ProgressState): { tone: NonNullable<PillProps["tone"]>; text: string } {
  switch (state.status) {
    case "loading":
      return { tone: "neutral", text: "Checking…" };
    case "failed":
      return { tone: "neutral", text: "Progress unknown" };
    case "loaded":
      break;
    default: {
      const unknown: never = state;
      throw new Error(`no badge for progress state ${JSON.stringify(unknown)}`);
    }
  }
  const { progress } = state;
  switch (progress.state) {
    case "none":
      return { tone: "neutral", text: "Not started" };
    case "running":
      return {
        tone: runTone("running"),
        text:
          progress.pages === null || progress.pages.length === 0
            ? `Running ${progress.cmd}`
            : `Running ${progress.cmd} · ${String(progress.pagesDone.length)}/${String(progress.pages.length)}`,
      };
    case "done":
      return { tone: runTone("done"), text: `Done: ${progress.cmd}` };
    case "failed":
      return { tone: runTone("failed"), text: `Failed in ${progress.cmd}` };
    default: {
      const unknown: never = progress;
      throw new Error(`no badge for progress ${JSON.stringify(unknown)}`);
    }
  }
}
