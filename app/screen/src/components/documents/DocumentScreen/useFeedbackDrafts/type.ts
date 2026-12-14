import type { DraftItem, DraftRemoval, Shown } from "@/lib/documents/draftItems";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { KeptReply, Send } from "@/lib/documents/readFeedback";
import type { DrawnBox, Reply } from "@/lib/documents/reply";

export type UseFeedbackDrafts = {
  /** The draft is read. */
  loaded: boolean;
  /** Whether the draft can be changed: it is read, and nothing is being saved or sent. */
  ready: boolean;
  /** Why the draft couldn't be read, in words for people; null when it was or is still being read. */
  readProblem: string | null;
  /** Everything in the draft, one item per thing it will send. */
  items: DraftItem[];
  /** The draft's answers and notes on the shown page's doubts, by the doubt's id. */
  onDoubts: ReadonlyMap<string, KeptReply>;
  /** What the draft says of each of the shown page's areas, by the area's number. */
  onAreas: ReadonlyMap<number, string>;
  /** What the draft says of the shown page as a whole, "" when nothing, and whether it is to be read in the order of its
   * boxes; null until the page is read, and for a page without areas. */
  onPage: { said: string; ordered: boolean } | null;
  /** The shown page's boxes in the draft, each with its letter: notes on its areas, and boxes a person drew. */
  boxes: PageBox[];
  /** The draft can be sent: it can be changed, and holds something. */
  canSend: boolean;
  sending: boolean;
  /** Why the last change to the draft made in the panel under the page failed, in words for people; null when it
   * didn't. */
  saveProblem: string | null;
  /** Why the last change made on the page, a box drawn, changed or taken out, failed; null when it didn't. */
  pageSaveProblem: string | null;
  /** The last send, while it is shown. */
  sent: Send | null;
  /** Why the last send failed, in words for people; null when it didn't. */
  sendProblem: string | null;
  /** Puts an answer to a doubt, or a note beside one, in the draft, in place of what it held for that doubt. */
  answer: (reply: Reply) => void;
  /** Puts a note on an area of the shown page in the draft, in place of the one it held for that area. A note on a flow
   * that was read is of what was read from the flow; one on any other area is of how the page is divided. */
  note: (on: Shown["areas"][number], said: string) => void;
  /** Puts a note on the shown page as a whole in the draft, in place of the one it held. */
  notePage: (said: string) => void;
  /** Says whether the shown page is to be read in the order of its boxes; for a page with two boxes or more. */
  order: (ordered: boolean) => void;
  /** Puts a box a person drew on the shown page in the draft, after the page's other boxes; resolves to whether the app took it. */
  draw: (box: DrawnBox) => Promise<boolean>;
  /** Puts box in place of the shown page's box at index, as it was moved, resized, relinked or rewritten; resolves to
   * whether the app took it. */
  changeBox: (index: number, box: DrawnBox) => Promise<boolean>;
  /** Takes one item out of the draft. */
  remove: (removal: DraftRemoval) => void;
  /** Takes the shown page's box at index out of the draft. */
  takeOutBox: (index: number) => void;
  /** Writes the draft into WORK. */
  send: () => void;
  /** Stops showing the last send or why it failed. */
  closeSent: () => void;
};
