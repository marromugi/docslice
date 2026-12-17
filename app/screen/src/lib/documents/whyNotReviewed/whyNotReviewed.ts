import type { Progress } from "@/lib/documents/readProgress";

/** Why a document standing at progress can't be marked reviewed yet, in words for people; null when it can. */
export function whyNotReviewed(progress: Progress): string | null {
  if (progress.state !== "written") return "Every page has to be written first.";
  if (progress.questions > 0) return "Answer Claude's questions first.";
  if (progress.drafts > 0) return "Send the comments written first.";
  if (progress.waiting > 0) return "Claude is still working on the comments sent.";
  return null;
}
