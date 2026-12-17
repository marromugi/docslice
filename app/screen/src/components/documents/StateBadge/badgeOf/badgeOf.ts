import type { PillProps } from "@/components/ui/Pill";
import type { ProgressState } from "@/hooks/documents/useProgresses";

function many(n: number, what: string): string {
  return `${String(n)} ${what}${n === 1 ? "" : "s"}`;
}

/** The pill that tells where a document stands: what waits for the person first, then for Claude, then how far it is
 * written. */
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
    case "older":
      return { tone: "neutral", text: "Made by an earlier version" };
    case "writing":
      return { tone: "accent", text: `Written ${String(progress.written)}/${String(progress.pages)}` };
    case "written":
      if (progress.questions > 0) return { tone: "warning", text: many(progress.questions, "question") };
      if (progress.waiting > 0) return { tone: "accent", text: `${many(progress.waiting, "comment")} with Claude` };
      return { tone: "success", text: "Written" };
    default: {
      const unknown: never = progress.state;
      throw new Error(`no badge for progress ${JSON.stringify(unknown)}`);
    }
  }
}
