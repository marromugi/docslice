/** Where a document's work stands with herdr, as the app's `dispatch.PaneState` says, and `off` when this app hands
 * nothing to herdr. */
export type PaneState = "off" | "away" | "none" | "queued" | "starting" | "working" | "blocked" | "idle" | "unknown" | "ended" | "lost";

export type Handoff = {
  state: PaneState;
  /** Why, when the job says; empty otherwise. */
  note: string;
  /** Something of the document is still to be written or answered. */
  left: boolean;
  /** It can be handed to herdr again. */
  again: boolean;
};
