import { useCallback, useMemo, useState } from "react";
import { usePolled } from "@/hooks/documents/usePolled";
import { type Comment, type Place, readView, type Spot, type View } from "@/lib/documents/readView";
import { type Draft, saveComments } from "@/lib/documents/saveComments";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { Light, Review, Writing } from "./type";

const wholePage: Place = { from: 0, to: 0, what: "", quote: "", nth: 0 };
const dark: Light = { spots: [], bring: false };

/** The id of the box a comment is written in. */
export const composerId = "comment-said";

type Held = { page: string; view: View | null; writing: Writing | null; problem: string | null; saving: boolean; light: Light; strong: Place | null };

function fresh(page: string): Held {
  return { page, view: null, writing: null, problem: null, saving: false, light: dark, strong: null };
}

/** A new comment begun beside another document than the one marked mark: its lines name something else there now. */
function placed(writing: Writing, mark: string): Writing {
  return writing.was !== null || writing.beside === mark ? writing : { ...writing, place: { ...writing.place, from: 0, to: 0, nth: 0 } };
}

/** Page n of the document with id as it was written, and what the person says of it. While a comment is written the
 * document stays as it was when it was begun, so its words stay where they are. */
export function useReview(id: number, n: number): Review {
  const read = useCallback((signal: AbortSignal) => readView(id, n, signal), [id, n]);
  const { value, failure, change } = usePolled(read);
  const page = `${String(id)}/${String(n)}`;
  const [state, setState] = useState(() => fresh(page));
  // Adjusted while rendering, not in an Effect, so a page never shows with another's comment.
  if (state.page !== page) setState(fresh(page));
  const { saving } = state;
  const view = state.view ?? value;
  const writing = useMemo(() => (state.writing === null || view == null ? state.writing : placed(state.writing, view.mark)), [state.writing, view]);

  const set = useCallback(
    (next: Partial<Held>) => {
      setState((was) => (was.page === page ? { ...was, ...next } : was));
    },
    [page],
  );

  return useMemo(() => {
    const drafts: Draft[] = view?.comments.filter((c) => !c.sent) ?? [];

    const unfinished = () => {
      if (writing === null || writing.said.trim() === "" || writing.said === writing.was?.said) return false;
      set({ problem: "Finish the comment you are writing first." });
      document.getElementById(composerId)?.focus();
      return true;
    };
    const begin = (next: Omit<Writing, "beside">) => {
      if (saving || unfinished() || view == null) return;
      set({ writing: { ...next, beside: view.mark }, view, problem: null });
    };
    const keep = (list: Draft[]) => {
      if (view == null || saving) return;
      set({ saving: true, problem: null });
      void saveComments(id, n, view.mark, list).then((written) => {
        if (written.ok) {
          change(written.value);
          set({ saving: false, writing: null, view: null });
          return;
        }
        // Let go of the document held: what stood in the way may be that it was rewritten.
        set({ saving: false, view: null, problem: writeFailureMessage(written, "save the comment") });
      });
    };
    const spotsOf = (marks: string[]): Spot[] =>
      marks.flatMap((mark) => {
        const spot = view?.places.get(mark);
        return spot === undefined ? [] : [spot];
      });
    const linesLit = (from: number, to: number) => view?.spots.slice(Math.max(0, from - 1), to).flat() ?? [];

    return {
      view,
      failure,
      change,
      writing,
      saving,
      problem: state.problem,
      light: state.light,
      strong: state.strong,
      write: (place) => {
        begin({ place, said: "", was: null, reply: 0, ask: 0 });
      },
      answer: (to) => {
        begin({ place: wholePage, said: "", was: null, reply: "reply" in to ? to.reply.id : 0, ask: "ask" in to ? to.ask.id : 0 });
      },
      choose: (ask, said) => {
        if (unfinished()) return;
        keep([...drafts.filter((d) => d.ask !== ask.id), { ...wholePage, id: 0, said, reply: 0, ask: ask.id }]);
      },
      edit: (comment: Comment) => {
        begin({ place: comment, said: comment.said, was: comment, reply: comment.reply, ask: comment.ask });
      },
      remove: (comment) => {
        if (unfinished()) return;
        keep(drafts.filter((d) => d.id !== comment.id));
      },
      type: (said) => {
        if (writing !== null) set({ writing: { ...writing, said } });
      },
      save: () => {
        if (writing === null || writing.said.trim() === "") return;
        const { was, place, reply, ask } = writing;
        const said = writing.said.trim();
        const { from, to, what, quote, nth } = place;
        keep(was === null ? [...drafts, { from, to, what, quote, nth, id: 0, said, reply, ask }] : drafts.map((d) => (d.id === was.id ? { ...d, said } : d)));
      },
      cancel: () => {
        set({ writing: null, view: null, problem: null });
      },
      unfinished,
      pointLines: (from, to, bring = false) => {
        set({ light: { spots: linesLit(from, to), bring } });
      },
      pointComment: (comment, bring = false) => {
        // A sent one by its marks, for its lines may have moved since.
        set({ strong: comment, light: { spots: comment.sent ? spotsOf(comment.marks) : linesLit(comment.from, comment.to), bring } });
      },
      leave: () => {
        set({ strong: null });
      },
    };
  }, [id, n, view, failure, writing, saving, state.problem, state.light, state.strong, set, change]);
}
