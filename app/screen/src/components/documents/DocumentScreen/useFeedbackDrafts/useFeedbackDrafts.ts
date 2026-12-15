import { useEffect, useState } from "react";
import type { ReadState } from "@/hooks/documents/useRead";
import { areasInForce } from "@/lib/documents/areasInForce";
import { areasToSend } from "@/lib/documents/areasToSend";
import { deleteDraft } from "@/lib/documents/deleteDraft";
import { boxOnArea } from "@/lib/documents/boxOnArea";
import { type DraftRemoval, draftItems, type Shown } from "@/lib/documents/draftItems";
import type { ReadFailure } from "@/lib/documents/getJson";
import { pageBoxes } from "@/lib/documents/pageBoxes";
import { type Feedback, type KeptReply, readFeedback, type Send } from "@/lib/documents/readFeedback";
import { type AreasReply, type DrawnBox, type Reply, targetOf } from "@/lib/documents/reply";
import { saveDraft } from "@/lib/documents/saveDraft";
import { sendFeedback } from "@/lib/documents/sendFeedback";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import { withAreaKind } from "@/lib/documents/withAreaKind";
import { withBox } from "@/lib/documents/withBox";
import { withDrawnBox } from "@/lib/documents/withDrawnBox";
import { withPageWords } from "@/lib/documents/withPageWords";
import { withNote } from "@/lib/documents/withNote";
import { withoutBoxes } from "@/lib/documents/withoutBoxes";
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

/** What a change the app took makes of the feedback; unread is why the app couldn't be asked again what it holds, when it
 * had to be. */
type Change = { next: (feedback: Feedback) => Feedback; unread?: ReadFailure };

/** Puts reply in the draft, was being the draft's reply on its target as far as this screen knows; resolves to what that
 * makes of the feedback. One put beside was, not in its place, means was left the draft without this screen being
 * told, as in a send whose answer was lost: the app is then asked for the whole again. */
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
 * the draft is read, and while a change is on its way, it can't be changed. A page's boxes stay after a send: the next
 * change on the page starts from them, as a send replaces all the CLI keeps of the page's areas. page is the page on
 * screen, and shown its areas once it is read and built. */
export function useFeedbackDrafts(id: number, page: number, shown: Shown | null): UseFeedbackDrafts {
  const [feedback, setFeedback] = useState<ReadState<Feedback>>({ status: "loading" });
  // Set once what the app holds can't be known any more, as in Change: nothing is changed or sent from then on.
  const [unread, setUnread] = useState<ReadFailure | null>(null);
  const [saving, setSaving] = useState(false);
  const [sending, setSending] = useState(false);
  // Said where the change was made: on the page, or in the panel below it.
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
  const all = feedback.status === "loaded" ? feedback.value.replies : [];
  const replies = all.filter((r) => r.sent === null);
  const ready = feedback.status === "loaded" && unread === null && !saving && !sending;

  /** Sends one change to the app; resolves to whether the app took it. A refusal is also said in saveProblem, so a
   * caller that needs no more than that leaves the result. */
  const change = (from: From, what: string, write: Promise<Written<Change>>) => {
    setSaving(true);
    setSaveProblem(null);
    return write.then(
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
  };

  const save = (reply: Reply, from: From) => {
    const was = replies.find((r) => targetOf(r.reply) === targetOf(reply));
    return change(from, "save it", savingReply(id, reply, was));
  };

  const areasOf = (page: number) => areasInForce(all, page).wanted;
  const deleteReply = (replyId: number, from: From) => change(from, "take it out of the draft", deletingReply(id, replyId));
  /** Has the next send leave the page with wanted; resolves to whether the app took it. */
  const keepAreas = (page: number, wanted: AreasReply | undefined, from: From): Promise<boolean> => {
    const { draft, sent } = areasInForce(all, page);
    const reply = areasToSend(page, wanted, sent?.reply);
    if (reply !== undefined) return save(reply, from);
    return draft === undefined ? Promise.resolve(true) : deleteReply(draft.id, from);
  };
  /** Has the next send leave the flow with said; words the last send left it with are not sent again, so the draft's
   * reply on the flow comes out. Resolves to whether the app took it. */
  const keepFlow = (page: number, flow: number, said: string): Promise<boolean> => {
    const reply: Reply = { on: "flow", page, flow, said };
    const sent = all.findLast((r) => r.sent !== null && targetOf(r.reply) === targetOf(reply));
    if (sent?.reply.on !== "flow" || sent.reply.said !== said) return save(reply, "panel");
    const draft = replies.find((r) => targetOf(r.reply) === targetOf(reply));
    return draft === undefined ? Promise.resolve(true) : deleteReply(draft.id, "panel");
  };

  const items = draftItems(replies, shown);
  const standing = [...new Set(all.map((r) => r.reply.page))].flatMap((page) => {
    const { draft, sent } = areasInForce(all, page);
    return draft === undefined && sent !== undefined ? [sent] : [];
  });
  const onDoubts = new Map<string, KeptReply>();
  const onAreas = new Map<number, string>();
  const areaKinds = new Map<number, string>();
  for (const kept of replies) {
    const { reply } = kept;
    if (reply.page === page && (reply.on === "answer" || reply.on === "said")) onDoubts.set(reply.id, kept);
  }
  // The note that stands on each flow of the page: the draft's, else the last sent, as for the boxes, so words sent
  // aren't offered to be put in the draft again.
  const flowNotes = new Map<number, string>();
  for (const kept of [...all.filter((r) => r.sent !== null), ...replies]) {
    const { reply } = kept;
    if (reply.page === page && reply.on === "flow") flowNotes.set(reply.flow, reply.said);
  }
  if (shown !== null) {
    const boxes = areasOf(shown.page)?.boxes ?? [];
    for (const { area, box } of shown.areas) {
      const on = box === null ? undefined : boxes[boxOnArea(boxes, shown.areas, box)];
      const said = area.flow ? flowNotes.get(area.n) : on?.said;
      if (said !== undefined) onAreas.set(area.n, said);
      if (on !== undefined) areaKinds.set(area.n, on.kind);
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
    readProblem: notRead === null ? null : readFailureMessage(notRead, "document"),
    items,
    sentItems: draftItems(standing, shown),
    canSend: ready && items.length > 0,
    onDoubts,
    onAreas,
    areaKinds,
    onPage: areasOf(page)?.said || undefined,
    ordered: shown === null ? null : (areasOf(shown.page)?.ordered ?? false),
    boxes: shown === null ? [] : pageBoxes(areasOf(shown.page), shown),
    sending,
    saveProblem: saveProblem?.from === "panel" ? saveProblem.text : null,
    pageSaveProblem: saveProblem?.from === "page" ? saveProblem.text : null,
    sent,
    sendProblem,
    answer: (reply) => {
      void save(reply, "panel");
    },
    note: ({ area, box }, said) => {
      if (shown === null) throw new Error("a note was put on an area of a page that isn't shown");
      if (area.flow) return keepFlow(shown.page, area.n, said);
      if (box === null) throw new Error("a note was put on an area with no place on the page");
      return keepAreas(shown.page, withNote(areasOf(shown.page), shown, { ...box, said }), "panel");
    },
    setAreaKind: (n, kind) => {
      const on = shown?.areas.find(({ area }) => area.n === n);
      if (shown === null || on === undefined) throw new Error(`area ${String(n)} was given a kind on a page that isn't shown`);
      const { area, box } = on;
      if (box === null) throw new Error(`area ${String(n)} was given a kind, and has no place on the page`);
      return keepAreas(shown.page, withAreaKind(areasOf(shown.page), shown, { area, box }, kind), "page");
    },
    order: (ordered) => {
      const current = areasOf(page);
      if (current !== undefined) void keepAreas(page, { ...current, ordered }, "panel");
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
    sayOfPage: (said) => keepAreas(page, withPageWords(areasOf(page), page, said), "page"),
    takeBackBoxes: () => {
      const current = areasOf(page);
      return current === undefined ? Promise.resolve(true) : keepAreas(page, withoutBoxes(current), "page");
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
