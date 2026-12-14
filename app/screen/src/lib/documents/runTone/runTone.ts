import type { Run } from "@/lib/documents/readProgress";

/** The look of a pill that tells a run's state. */
export function runTone(state: Run["state"]): "accent" | "success" | "danger" {
  switch (state) {
    case "running":
      return "accent";
    case "done":
      return "success";
    case "failed":
      return "danger";
    default: {
      const unknown: never = state;
      throw new Error(`no tone for run state ${String(unknown)}`);
    }
  }
}
