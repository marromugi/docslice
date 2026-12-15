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
  /** The notes and boxes of the last send that still stand, on the pages whose areas the draft says nothing of. */
  sentItems: DraftItem[];
  /** The draft's answers and notes on the shown page's doubts, by the doubt's id. */
  onDoubts: ReadonlyMap<string, KeptReply>;
  /** The note that stands on each of the shown page's areas, by the area's number: the draft's, else the last sent. */
  onAreas: ReadonlyMap<number, string>;
  /** The kind each of the shown page's areas is given by the box that stands on it, by the area's number; an area with no
   * box on it is left out. */
  areaKinds: ReadonlyMap<number, string>;
  /** What a person wrote of the shown page as a whole, that stands: the draft's, else the last sent; undefined when
   * nothing is. */
  onPage: string | undefined;
  /** Whether the shown page is to be read in the order of its boxes, as the boxes that stand say; null until the page
   * is read and built. */
  ordered: boolean | null;
  /** The shown page's boxes that stand, each with its letter: notes on its areas, and boxes a person drew. They are the
   * draft's, or the last sent while the draft says nothing of the page's areas. */
  boxes: PageBox[];
  /** The draft can be sent: it can be changed, and holds something. */
  canSend: boolean;
  sending: boolean;
  /** Why the last change to the draft made in the panel under the page failed, in words for people; null when it
   * didn't. */
  saveProblem: string | null;
  /** Why the last change made on the page failed, a box drawn, changed or taken out, all of them taken back, or words
   * about the whole page; null when it didn't. */
  pageSaveProblem: string | null;
  /** The last send, while it is shown. */
  sent: Send | null;
  /** Why the last send failed, in words for people; null when it didn't. */
  sendProblem: string | null;
  /** Puts an answer to a doubt, or a note beside one, in the draft, in place of what it held for that doubt. */
  answer: (reply: Reply) => void;
  /** Puts a note on an area of the shown page in the draft, in place of the one it held for that area; resolves to
   * whether the app took it. A note on a flow that was read is of what was read from the flow; one on any other area is
   * of how the page is divided. */
  note: (on: Shown["areas"][number], said: string) => Promise<boolean>;
  /** Gives an area of the shown page, by its number, a kind in the draft: the box on it takes the kind, else one is put
   * over it. Resolves to whether the app took it. */
  setAreaKind: (area: number, kind: string) => Promise<boolean>;
  /** Says whether the shown page is to be read in the order of its boxes; for a page with two boxes or more. */
  order: (ordered: boolean) => void;
  /** Puts a box a person drew on the shown page in the draft, after the page's other boxes; resolves to whether the app took it. */
  draw: (box: DrawnBox) => Promise<boolean>;
  /** Puts box in place of the shown page's box at index, as it was moved, resized, relinked or rewritten; resolves to
   * whether the app took it. */
  changeBox: (index: number, box: DrawnBox) => Promise<boolean>;
  /** Takes one item out of the draft, or takes back one sent: the draft then holds the rest of its page. */
  remove: (removal: DraftRemoval) => void;
  /** Takes the shown page's box at index out, as remove does. */
  takeOutBox: (index: number) => void;
  /** Puts what a person wrote of the shown page as a whole in the draft, in place of what stood; resolves to whether the
   * app took it. */
  sayOfPage: (said: string) => Promise<boolean>;
  /** Takes back every box and note on the shown page's areas, the ones sent included; what is written of the whole page
   * stays, and so does all that is on its doubts and flows. Resolves to whether the app took it. */
  takeBackBoxes: () => Promise<boolean>;
  /** Writes the draft into WORK. */
  send: () => void;
  /** Stops showing the last send or why it failed. */
  closeSent: () => void;
};
