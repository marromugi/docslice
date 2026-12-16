import type { DraftItem } from "@/lib/documents/draftItems";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { Send } from "@/lib/documents/readFeedback";
import type { At, Piece, WordsLines } from "@/lib/documents/reply";

export type UseFeedbackDrafts = {
  /** The draft is read. */
  loaded: boolean;
  /** Whether the draft can be changed: it is read, and nothing is being saved or sent. */
  ready: boolean;
  /** Why the draft couldn't be read, in words for people; null when it was or is still being read. */
  readProblem: string | null;
  /** Everything in the draft, one item per reply. */
  items: DraftItem[];
  /** What the draft says to improve of the whole of the shown page; undefined when it says nothing. */
  words: string | undefined;
  /** The comments the draft holds on lines of the shown page's page.md. */
  lines: WordsLines[];
  /** The boxes the draft holds for the shown page, each with its letter and the comment on it. */
  boxes: PageBox[];
  /** How many times the document's draft was sent. */
  sends: number;
  /** The draft can be sent: it can be changed, and holds something. */
  canSend: boolean;
  sending: boolean;
  /** Why the last change to the draft made in the panel under the page failed, in words for people; null when it
   * didn't. */
  saveProblem: string | null;
  /** Why the last change made on the page failed, to its boxes or its words; null when it didn't. */
  pageSaveProblem: string | null;
  /** Why the last change to the comments on page.md's lines failed; null when it didn't. */
  linesSaveProblem: string | null;
  /** The last send, while it is shown. */
  sent: Send | null;
  /** Why the last send failed, in words for people; null when it didn't. */
  sendProblem: string | null;
  /** Puts a box drawn on the shown page in the draft, after the page's other boxes; resolves to whether the app took it. */
  draw: (at: At) => Promise<boolean>;
  /** Puts the shown page's box at index at another place; resolves to whether the app took it. */
  reshapeBox: (index: number, at: At) => Promise<boolean>;
  /** Puts what a person wrote on the shown page's box at index in the draft, in place of what it held; resolves to whether
   * the app took it. */
  sayOfBox: (index: number, said: string) => Promise<boolean>;
  /** Takes the shown page's box at index out of the draft; the boxes after it move up a letter. */
  takeOutBox: (index: number) => void;
  /** Puts what a person wrote on a piece of the shown page's page.md in the draft, in place of what it held for that piece;
   * nothing written takes the comment out. Resolves to whether the app took it. */
  sayOfLines: (piece: Piece, said: string) => Promise<boolean>;
  /** Puts what a person wrote to improve of the whole of the shown page in the draft, in place of what it held; nothing written takes
   * the words out and leaves the rest. Resolves to whether the app took it. */
  sayOfPage: (said: string) => Promise<boolean>;
  /** Takes the reply with that id out of the draft: all that was written of its page. */
  remove: (replyId: number) => void;
  /** Writes the draft into WORK. */
  send: () => void;
  /** Stops showing the last send or why it failed. */
  closeSent: () => void;
};
