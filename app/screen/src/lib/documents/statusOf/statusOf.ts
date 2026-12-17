import type { ProgressState } from "@/hooks/documents/useProgresses";

/** The sections of the document list, in the order they are shown: what waits for the person first. */
export const statuses = [
  { status: "questions", label: "Questions for you" },
  { status: "toReview", label: "To review" },
  { status: "withClaude", label: "With Claude" },
  { status: "notStarted", label: "Not started" },
  { status: "reviewed", label: "Reviewed" },
  { status: "unknown", label: "Progress unknown" },
  { status: "checking", label: "Checking…" },
] as const;

export type Status = (typeof statuses)[number]["status"];

/** The section of the list a document goes in, from where it stands and whether a person marked it reviewed. A mark
 * counts only while nothing on the document is open. */
export function statusOf(reviewed: boolean, state: ProgressState): Status {
  switch (state.status) {
    case "loading":
      return "checking";
    case "failed":
      return "unknown";
    case "loaded":
      break;
    default: {
      const unknown: never = state;
      throw new Error(`no status for progress state ${JSON.stringify(unknown)}`);
    }
  }
  const { progress } = state;
  if (progress.questions > 0) return "questions";
  switch (progress.state) {
    case "none":
    case "older":
      return "notStarted";
    case "writing":
      return "withClaude";
    case "written":
      if (progress.waiting > 0) return "withClaude";
      return reviewed && progress.drafts === 0 ? "reviewed" : "toReview";
    default: {
      const unknown: never = progress.state;
      throw new Error(`no status for progress ${JSON.stringify(unknown)}`);
    }
  }
}
