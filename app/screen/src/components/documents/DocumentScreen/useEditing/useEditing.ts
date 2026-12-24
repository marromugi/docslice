import { useCallback, useEffect, useState } from "react";
import { type PageText, readPageText, savePageText } from "@/lib/documents/pageText";
import { readFailureMessage } from "@/lib/documents/readFailureMessage";
import type { View } from "@/lib/documents/readView";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { Editing } from "./type";

type Held = { page: string; from: PageText | null; text: string; busy: boolean; problem: string | null; notice: string | null };

function fresh(page: string): Held {
  return { page, from: null, text: "", busy: false, problem: null, notice: null };
}

/** Editing the document of page n of the document with id by hand; change takes the page as it is once saved. */
export function useEditing(id: number, n: number, change: (view: View) => void): Editing {
  const page = `${String(id)}/${String(n)}`;
  const [state, setState] = useState(() => fresh(page));
  // Adjusted while rendering, not in an Effect, so a page never shows with another's text.
  if (state.page !== page) setState(fresh(page));
  const set = useCallback(
    (next: Partial<Held>) => {
      setState((was) => (was.page === page ? { ...was, ...next } : was));
    },
    [page],
  );
  const { from, text, busy, problem, notice } = state;
  const changed = from !== null && text !== from.text;

  useEffect(() => {
    if (!changed) return;
    const ask = (event: BeforeUnloadEvent) => {
      event.preventDefault();
    };
    window.addEventListener("beforeunload", ask);
    return () => {
      window.removeEventListener("beforeunload", ask);
    };
  }, [changed]);

  return {
    text: from === null ? null : text,
    busy,
    problem,
    notice,
    begin: () => {
      if (busy || from !== null) return;
      set({ busy: true, problem: null, notice: null });
      void readPageText(id, n, new AbortController().signal).then((read) => {
        set(read.ok ? { busy: false, from: read.value, text: read.value.text } : { busy: false, problem: readFailureMessage(read.failure, "page") });
      });
    },
    type: (next) => {
      set({ text: next });
    },
    save: () => {
      if (from === null || busy) return;
      if (!changed) {
        set(fresh(page));
        return;
      }
      set({ busy: true, problem: null });
      void savePageText(id, n, { mark: from.mark, text }).then((written) => {
        if (!written.ok) {
          set({ busy: false, problem: writeFailureMessage(written, "save the document") });
          return;
        }
        change(written.value.view);
        set({ ...fresh(page), notice: written.value.stale ? "Saved. The whole document.md was not joined anew: it will be once every comment sent has its answer." : null });
      });
    },
    cancel: () => {
      if (!busy) set(fresh(page));
    },
    unfinished: () => {
      if (!changed) return false;
      set({ problem: "Save what you edited, or cancel, first." });
      return true;
    },
  };
}
