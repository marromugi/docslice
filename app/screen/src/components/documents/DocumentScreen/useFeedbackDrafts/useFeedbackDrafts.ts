import { useEffect, useRef, useState } from "react";
import type { ReadState } from "@/hooks/documents/useRead";
import { deleteDraft } from "@/lib/documents/deleteDraft";
import { draftItems } from "@/lib/documents/draftItems";
import type { ReadFailure } from "@/lib/documents/getJson";
import { pageBoxes } from "@/lib/documents/pageBoxes";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { type Feedback, type KeptReply, readFeedback, type Send } from "@/lib/documents/readFeedback";
import { type Reply, type WordsBox } from "@/lib/documents/reply";
import { samePiece } from "@/lib/documents/samePiece";
import { saveDraft } from "@/lib/documents/saveDraft";
import { sendFeedback } from "@/lib/documents/sendFeedback";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { Written } from "@/lib/documents/writeJson";
import type { UseFeedbackDrafts } from "./type";

/** Where a change to the draft was made. */
type From = "page" | "lines" | "panel";

/** The feedback after one reply was put: in place of the one with its id, else after the others. */
function putting(kept: KeptReply) {
  return (feedback: Feedback): Feedback => ({
    ...feedback,
    replies: feedback.replies.some((r) => r.id === kept.id) ? feedback.replies.map((r) => (r.id === kept.id ? kept : r)) : [...feedback.replies, kept],
  });
}

function removing(replyId: number) {
  return (feedback: Feedback): Feedback => ({ ...feedback, replies: feedback.replies.filter((r) => r.id !== replyId) });
}

/** What a change the app took makes of the feedback; unread is why the app couldn't be asked again what it holds, when it
 * had to be. */
type Change = { next: (feedback: Feedback) => Feedback; unread?: ReadFailure };

/** Puts reply in the draft, was being the draft's reply on its page as far as this screen knows; resolves to what that
 * makes of the feedback. One put beside was, not in its place, means was left the draft without this screen being
 * told, as by a send whose answer was lost: the app is then asked for the whole again. */
async function savingReply(id: number, reply: Reply, was: KeptReply | undefined): Promise<Written<Change>> {
  const result = await saveDraft(id, reply);
  if (!result.ok) return result;
  const kept = result.value;
  if (was === undefined || was.id === kept.id) return { ok: true, value: { next: putting(kept) } };
  const read = await readFeedback(id, new AbortController().signal);
  return { ok: true, value: read.ok ? { next: () => read.value } : { next: putting(kept), unread: read.failure } };
}

async function deletingReply(id: number, replyId: number): Promise<Written<Change>> {
  const result = await deleteDraft(id, replyId);
  return result.ok ? { ok: true, value: { next: removing(replyId) } } : result;
}

/** The draft of feedback for the document with id: read from the app once, and changed and sent from the handlers of
 * what the person does. One change goes to the app at a time, so no answer can come back after a later one; until
 * the draft is read, and while a change is on its way, it can't be changed. A send leaves the draft empty. page is the
 * page on screen. */
export function useFeedbackDrafts(id: number, page: number): UseFeedbackDrafts {
  const [feedback, setFeedback] = useState<ReadState<Feedback>>({ status: "loading" });
  // Set once what the app holds can't be known any more, as in Change: nothing is changed or sent from then on.
  const [unread, setUnread] = useState<ReadFailure | null>(null);
  const [saving, setSaving] = useState(false);
  // The last change made: a send waits for it, as leaving a box's field for the send button saves what was typed in it.
  const lastChange = useRef<Promise<boolean>>(Promise.resolve(true));
  const [sending, setSending] = useState(false);
  // Said where the change was made: on the page, beside page.md's lines, or in the panel below.
  const [saveProblem, setSaveProblem] = useState<{ text: string; from: From } | null>(null);
  const [sendProblem, setSendProblem] = useState<string | null>(null);
  const [sent, setSent] = useState<Send | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    readFeedback(id, controller.signal).then(
      (result) => {
        if (controller.signal.aborted) return;
        setFeedback(result.ok ? { status: "loaded", value: result.value } : { status: "failed", failure: result.failure });
      },
      (error: unknown) => {
        if (controller.signal.aborted) return;
        setFeedback(() => {
          throw new Error("reading the draft failed in a way it does not return", { cause: error });
        });
      },
    );
    return () => {
      controller.abort();
    };
  }, [id]);

  const notRead = feedback.status === "failed" ? feedback.failure : unread;
  const replies = feedback.status === "loaded" ? feedback.value.replies : [];
  const ready = feedback.status === "loaded" && unread === null && !saving && !sending;

  /** Sends one change to the app; resolves to whether the app took it. A refusal is also said in saveProblem, so a
   * caller that needs no more than that leaves the result. */
  const change = (from: From, what: string, write: Promise<Written<Change>>) => {
    setSaving(true);
    setSaveProblem(null);
    const done = write.then(
      (result) => {
        setSaving(false);
        if (!result.ok) {
          setSaveProblem({ text: writeFailureMessage(result, what), from });
          return false;
        }
        const { next, unread: failure } = result.value;
        if (failure !== undefined) setUnread(failure);
        setFeedback((f) => (f.status === "loaded" ? { status: "loaded", value: next(f.value) } : f));
        return true;
      },
      (error: unknown) => {
        setFeedback(() => {
          throw new Error(`changing the draft failed in a way it does not return`, { cause: error });
        });
        return false;
      },
    );
    lastChange.current = done;
    return done;
  };

  const deleteReply = (replyId: number, from: From) => change(from, "take it out of the draft", deletingReply(id, replyId));

  const onPage = replies.find((r) => r.reply.page === page);
  const words: Reply = onPage?.reply ?? { page, said: "", lines: [], boxes: [] };
  /** Has the draft hold the page's words with part changed, or nothing when none are left; resolves to whether the app
   * took it. */
  const keepWords = (part: Partial<Omit<Reply, "page">>, from: From): Promise<boolean> => {
    const reply = { ...words, ...part };
    if (reply.said !== "" || reply.lines.length > 0 || reply.boxes.length > 0) return change(from, "save it", savingReply(id, reply, onPage));
    return onPage === undefined ? Promise.resolve(true) : deleteReply(onPage.id, from);
  };

  const changeBox = (index: number, change: Partial<WordsBox>): Promise<boolean> => {
    if (words.boxes[index] === undefined) return Promise.resolve(false);
    return keepWords({ boxes: words.boxes.map((box, i) => (i === index ? { ...box, ...change } : box)) }, "page");
  };

  const items = draftItems(replies);
  return {
    loaded: feedback.status === "loaded",
    ready,
    readProblem: notRead === null ? null : readFailureMessage(notRead, "document"),
    items,
    canSend: notRead === null && !sending && items.length > 0,
    words: words.said || undefined,
    lines: words.lines,
    boxes: pageBoxes(words),
    sends: feedback.status === "loaded" ? feedback.value.sends.length : 0,
    sending,
    saveProblem: saveProblem?.from === "panel" ? saveProblem.text : null,
    pageSaveProblem: saveProblem?.from === "page" ? saveProblem.text : null,
    linesSaveProblem: saveProblem?.from === "lines" ? saveProblem.text : null,
    sent,
    sendProblem,
    draw: (at) => keepWords({ boxes: [...words.boxes, { at, said: "" }] }, "page"),
    reshapeBox: (index, at) => changeBox(index, { at }),
    sayOfBox: (index, said) => changeBox(index, { said }),
    takeOutBox: (index) => {
      void keepWords({ boxes: words.boxes.filter((_, i) => i !== index) }, "page");
    },
    sayOfLines: (piece, said) => {
      const { from, to, text } = piece;
      const there = words.lines.some((l) => samePiece(l, piece));
      const lines = there ? words.lines.map((l) => (samePiece(l, piece) ? { ...l, said } : l)) : [...words.lines, { from, to, text, said }];
      return keepWords({ lines: lines.filter((l) => l.said !== "") }, "lines");
    },
    sayOfPage: (said) => keepWords({ said }, "page"),
    remove: (replyId) => {
      void deleteReply(replyId, "panel");
    },
    send: () => {
      setSending(true);
      setSendProblem(null);
      setSent(null);
      const sent = (saving ? lastChange.current : Promise.resolve(true)).then((saved) => (saved ? sendFeedback(id) : null));
      sent.then(
        (result) => {
          setSending(false);
          if (result === null) return; // the change was refused, which is said where it was made
          if (!result.ok) {
            setSendProblem(writeFailureMessage(result, "send the feedback"));
            return;
          }
          const { send } = result.value;
          setSent(send);
          setFeedback((f) => (f.status === "loaded" ? { status: "loaded", value: { replies: [], sends: [...f.value.sends, send] } } : f));
        },
        (error: unknown) => {
          setFeedback(() => {
            throw new Error("sending the feedback failed in a way it does not return", { cause: error });
          });
        },
      );
    },
    closeSent: () => {
      setSent(null);
      setSendProblem(null);
    },
  };
}
