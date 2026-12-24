import { useEffect, useState } from "react";
import { answerTidy, type Tidy } from "@/lib/documents/tidies";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { Answers, Given } from "./type";

type Kept = ReadonlyMap<number, Given>;

/** What was answered of each tidying and not sent, so it is there after a look at another screen. */
const kept = new Map<number, Kept>();

const nothing: Kept = new Map();
const unanswered: Given = { answer: null, said: "" };

/** What the person answers to the pages of a tidying, kept here until it is sent; onSent gets the tidying as it then
 * stands. */
export function useAnswers(id: number, tidy: Tidy | undefined, onSent: (tidy: Tidy) => void): Answers {
  const [given, setGiven] = useState<Kept>(() => kept.get(id) ?? nothing);
  const [sending, setSending] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const pages = tidy?.state === "review" ? tidy.pages : [];

  const change = (next: Kept) => {
    kept.set(id, next);
    setGiven(next);
    setProblem(null);
  };
  const of = (n: number) => given.get(n) ?? unanswered;
  const changed = pages.filter(({ n }) => of(n).answer === "back" || of(n).answer === "change").map((p) => p.document);
  const unsent = pages.length > 0 && given.size > 0;

  useEffect(() => {
    if (!unsent) return;
    const stay = (event: BeforeUnloadEvent) => {
      event.preventDefault();
    };
    window.addEventListener("beforeunload", stay);
    return () => {
      window.removeEventListener("beforeunload", stay);
    };
  }, [unsent]);

  return {
    of,
    give: (n, part) => {
      change(new Map(given).set(n, { ...of(n), ...part }));
    },
    left: pages.filter(({ n }) => of(n).answer === null || (of(n).answer === "change" && of(n).said.trim() === "")).length,
    unreviewed: (tidy?.documents ?? []).filter((d) => !d.reviewed && changed.includes(d.id)).map((d) => d.name),
    keepRest: () => {
      const next = new Map(given);
      for (const { n } of pages) if (of(n).answer === null) next.set(n, { ...of(n), answer: "keep" });
      change(next);
    },
    sending,
    problem,
    send: () => {
      setSending(true);
      setProblem(null);
      const answers = pages.flatMap(({ n }) => {
        const { answer, said } = of(n);
        return answer === null ? [] : [{ n, answer, said: answer === "change" ? said.trim() : "" }];
      });
      void answerTidy(id, answers).then((sent) => {
        setSending(false);
        if (!sent.ok) {
          setProblem(writeFailureMessage(sent, "send the review"));
          return;
        }
        kept.delete(id);
        setGiven(nothing);
        onSent(sent.value);
      });
    },
  };
}
