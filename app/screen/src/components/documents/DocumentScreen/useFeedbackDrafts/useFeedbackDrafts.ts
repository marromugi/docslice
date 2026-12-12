import { useEffect, useState } from "react";
import type { ReadState } from "@/hooks/documents/useRead";
import { deleteDraft } from "@/lib/documents/deleteDraft";
import { draftItems, type Shown } from "@/lib/documents/draftItems";
import { type Feedback, type KeptReply, readFeedback, type Send } from "@/lib/documents/readFeedback";
import type { DrawnBox, Reply } from "@/lib/documents/reply";
import { saveDraft } from "@/lib/documents/saveDraft";
import { sendFeedback } from "@/lib/documents/sendFeedback";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { sameArea } from "@/lib/documents/sameArea";
import { withNote } from "@/lib/documents/withNote";
import { withoutNote } from "@/lib/documents/withoutNote";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { Written } from "@/lib/documents/writeJson";
import type { UseFeedbackDrafts } from "./type";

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
 * the draft is read, and while a change is on its way, it can't be changed. page is the page on screen, and shown its
 * areas once it is read and built. */
export function useFeedbackDrafts(id: number, page: number, shown: Shown | null): UseFeedbackDrafts {
  const [feedback, setFeedback] = useState<ReadState<Feedback>>({ status: "loading" });
  const [saving, setSaving] = useState(false);
  const [sending, setSending] = useState(false);
  const [saveProblem, setSaveProblem] = useState<string | null>(null);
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

  const replies = feedback.status === "loaded" ? feedback.value.replies.filter((r) => r.sent === null) : [];
  const ready = feedback.status === "loaded" && !saving && !sending;

  const change = (what: string, write: Promise<Written<KeptReply | null>>, apply: (value: KeptReply | null) => (feedback: Feedback) => Feedback) => {
    setSaving(true);
    setSaveProblem(null);
    write.then(
      (result) => {
        setSaving(false);
        if (!result.ok) {
          setSaveProblem(writeFailureMessage(result, what));
          return;
        }
        setFeedback((f) => (f.status === "loaded" ? { status: "loaded", value: apply(result.value)(f.value) } : f));
      },
      (error: unknown) => {
        setFeedback(() => {
          throw new Error(`changing the draft failed in a way it does not return`, { cause: error });
        });
      },
    );
  };

  const save = (reply: Reply) => {
    change("save it", saveDraft(id, reply), (kept) => (kept === null ? (f) => f : putting(kept)));
  };

  const areasOf = (page: number) => {
    const kept = replies.find((r) => r.reply.on === "areas" && r.reply.page === page)?.reply;
    return kept?.on === "areas" ? kept : undefined;
  };

  const items = draftItems(replies, shown);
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

  return {
    loaded: feedback.status === "loaded",
    ready,
    readProblem: feedback.status === "failed" ? readFailureMessage(feedback.failure, "document") : null,
    items,
    canSend: ready && items.length > 0,
    onDoubts,
    onAreas,
    saving,
    sending,
    saveProblem,
    sent,
    sendProblem,
    answer: save,
    note: (box: DrawnBox) => {
      save(withNote(areasOf(page), page, box));
    },
    remove: ({ replyId, note }) => {
      const kept = replies.find((r) => r.id === replyId);
      if (kept === undefined) return;
      const left = note === undefined || kept.reply.on !== "areas" ? null : withoutNote(kept.reply, note);
      if (left === null) change("take it out of the draft", deleteDraft(id, replyId), () => removing(replyId));
      else save(left);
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
