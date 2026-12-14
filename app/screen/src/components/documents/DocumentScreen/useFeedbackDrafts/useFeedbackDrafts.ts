import { useEffect, useState } from "react";
import type { ReadState } from "@/hooks/documents/useRead";
import { areasInForce } from "@/lib/documents/areasInForce";
import { areasToSend } from "@/lib/documents/areasToSend";
import { deleteDraft } from "@/lib/documents/deleteDraft";
import { type DraftRemoval, draftItems, type Shown } from "@/lib/documents/draftItems";
import { pageBoxes } from "@/lib/documents/pageBoxes";
import { type Feedback, type KeptReply, readFeedback, type Send } from "@/lib/documents/readFeedback";
import type { AreasReply, DrawnBox, Reply } from "@/lib/documents/reply";
import { saveDraft } from "@/lib/documents/saveDraft";
import { sendFeedback } from "@/lib/documents/sendFeedback";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { sameArea } from "@/lib/documents/sameArea";
import { withBox } from "@/lib/documents/withBox";
import { withDrawnBox } from "@/lib/documents/withDrawnBox";
import { withNote } from "@/lib/documents/withNote";
import { withoutNote } from "@/lib/documents/withoutNote";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { Written } from "@/lib/documents/writeJson";
import type { UseFeedbackDrafts } from "./type";

/** Where a change to the draft was made. */
type From = "page" | "panel";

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

/** The draft of feedback for the document with id: read from the app once, and changed and sent from the handlers of
 * what the person does. One change goes to the app at a time, so no answer can come back after a later one; until
 * the draft is read, and while a change is on its way, it can't be changed. A page's boxes stay after a send: the next
 * change on the page starts from them, as a send replaces all the CLI keeps of the page's areas. page is the page on
 * screen, and shown its areas once it is read and built. */
export function useFeedbackDrafts(id: number, page: number, shown: Shown | null): UseFeedbackDrafts {
  const [feedback, setFeedback] = useState<ReadState<Feedback>>({ status: "loading" });
  const [saving, setSaving] = useState(false);
  const [sending, setSending] = useState(false);
  // Said where the change was made: on the page (a box drawn, changed or taken out there), or in the panel below it.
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

  const all = feedback.status === "loaded" ? feedback.value.replies : [];
  const replies = all.filter((r) => r.sent === null);
  const ready = feedback.status === "loaded" && !saving && !sending;

  /** Sends one change to the app; resolves to whether the app took it. A refusal is also said in saveProblem, so a
   * caller that needs no more than that leaves the result. */
  const change = (from: From, what: string, write: Promise<Written<KeptReply | null>>, apply: (value: KeptReply | null) => (feedback: Feedback) => Feedback) => {
    setSaving(true);
    setSaveProblem(null);
    return write.then(
      (result) => {
        setSaving(false);
        if (!result.ok) {
          setSaveProblem({ text: writeFailureMessage(result, what), from });
          return false;
        }
        setFeedback((f) => (f.status === "loaded" ? { status: "loaded", value: apply(result.value)(f.value) } : f));
        return true;
      },
      (error: unknown) => {
        setFeedback(() => {
          throw new Error(`changing the draft failed in a way it does not return`, { cause: error });
        });
        return false;
      },
    );
  };

  const save = (reply: Reply, from: From) => change(from, "save it", saveDraft(id, reply), (kept) => (kept === null ? (f) => f : putting(kept)));

  const areasOf = (page: number) => areasInForce(all, page).wanted;
  const deleteReply = (replyId: number, from: From) => change(from, "take it out of the draft", deleteDraft(id, replyId), () => removing(replyId));
  /** Has the next send leave the page with wanted; resolves to whether the app took it. */
  const keepAreas = (page: number, wanted: AreasReply | undefined, from: From): Promise<boolean> => {
    const { draft, sent } = areasInForce(all, page);
    const reply = areasToSend(page, wanted, sent?.reply);
    if (reply !== undefined) return save(reply, from);
    return draft === undefined ? Promise.resolve(true) : deleteReply(draft.id, from);
  };

  const items = draftItems(replies, shown);
  const standing = [...new Set(all.map((r) => r.reply.page))].flatMap((page) => {
    const { draft, sent } = areasInForce(all, page);
    return draft === undefined && sent !== undefined ? [sent] : [];
  });
  const onDoubts = new Map<string, KeptReply>();
  const onAreas = new Map<number, string>();
  for (const kept of replies) {
    const { reply } = kept;
    if (reply.page === page && (reply.on === "answer" || reply.on === "said")) onDoubts.set(reply.id, kept);
  }
  if (shown !== null) {
    const areas = areasOf(shown.page);
    for (const { area, box } of shown.areas) {
      const said = box === null ? undefined : areas?.boxes.find((b) => sameArea(b, box))?.said;
      if (said !== undefined) onAreas.set(area.n, said);
    }
  }

  const remove = ({ replyId, note }: DraftRemoval) => {
    const reply = all.find((r) => r.id === replyId)?.reply;
    if (reply === undefined) return;
    if (reply.on === "areas" && note !== undefined) void keepAreas(reply.page, withoutNote(reply, note) ?? undefined, "panel");
    else void deleteReply(replyId, "panel");
  };

  return {
    loaded: feedback.status === "loaded",
    ready,
    readProblem: feedback.status === "failed" ? readFailureMessage(feedback.failure, "document") : null,
    items,
    sentItems: draftItems(standing, shown),
    canSend: ready && items.length > 0,
    onDoubts,
    onAreas,
    boxes: shown === null ? [] : pageBoxes(areasOf(shown.page), shown),
    saving,
    sending,
    saveProblem: saveProblem?.from === "panel" ? saveProblem.text : null,
    pageSaveProblem: saveProblem?.from === "page" ? saveProblem.text : null,
    sent,
    sendProblem,
    answer: (reply) => {
      void save(reply, "panel");
    },
    note: (box: DrawnBox) => {
      void keepAreas(page, withNote(areasOf(page), page, box), "panel");
    },
    draw: (box: DrawnBox) => {
      return keepAreas(page, withDrawnBox(areasOf(page), page, box), "page");
    },
    changeBox: (index, box) => {
      const current = areasOf(page);
      if (current === undefined) return Promise.resolve(false);
      return keepAreas(page, withBox(current, index, box), "page");
    },
    remove,
    takeOutBox: (index) => {
      const current = areasOf(page);
      if (current !== undefined) void keepAreas(page, withoutNote(current, index) ?? undefined, "page");
    },
    send: () => {
      setSending(true);
      setSendProblem(null);
      setSent(null);
      sendFeedback(id).then(
        (result) => {
          setSending(false);
          if (!result.ok) {
            setSendProblem(writeFailureMessage(result, "send the feedback"));
            return;
          }
          setSent(result.value.send);
          setFeedback((f) => (f.status === "loaded" ? { status: "loaded", value: result.value.replies.reduce((v, kept) => putting(kept)(v), f.value) } : f));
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
