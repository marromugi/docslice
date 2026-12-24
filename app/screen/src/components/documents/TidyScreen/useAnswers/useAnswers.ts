import { useEffect, useState } from "react";
import { answerTidy, type Proposal, type Tidy } from "@/lib/documents/tidies";
import { writeFailureMessage } from "@/lib/documents/writeFailureMessage";
import type { Answers, Given, OwnGiven } from "./type";

type Kept = { given: ReadonlyMap<number, Given>; own: OwnGiven[] };

/** What was answered of each tidying and not sent, so it is there after a look at another screen. */
const kept = new Map<number, Kept>();

const nothing: Kept = { given: new Map(), own: [] };

function fresh(proposal: Proposal | undefined): Given {
  return { answer: null, option: proposal !== undefined && proposal.options.length > 0 ? 1 : 0, except: [], said: "" };
}

/** What the person answers to the proposals of a tidying, kept here until it is sent; onSent gets the tidying as it then
 * stands. */
export function useAnswers(id: number, tidy: Tidy | undefined, onSent: (tidy: Tidy) => void): Answers {
  const [state, setState] = useState<Kept>(() => kept.get(id) ?? nothing);
  const [sending, setSending] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const proposals = tidy?.state === "proposed" ? tidy.proposals : [];

  const change = (next: Kept) => {
    kept.set(id, next);
    setState(next);
    setProblem(null);
  };
  const of = (n: number) => state.given.get(n) ?? fresh(proposals.find((p) => p.n === n));
  const taken = [
    ...proposals.flatMap((p) => {
      const { answer, except } = of(p.n);
      return answer === null || answer === "skip" ? [] : p.places.filter((_, i) => !except.includes(i + 1));
    }),
    ...(tidy?.state === "proposed" ? state.own.map((o) => o.place) : []),
  ].map((place) => place.document);
  const lacking = (given: Given) => given.answer === null || (given.answer === "change" && given.said.trim() === "");
  const unsent = tidy?.state === "proposed" && (state.own.length > 0 || state.given.size > 0);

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
      change({ ...state, given: new Map(state.given).set(n, { ...of(n), ...part }) });
    },
    own: state.own,
    add: (place) => {
      change({ ...state, own: [...state.own, { key: Math.max(0, ...state.own.map((o) => o.key)) + 1, said: "", place }] });
    },
    write: (key, said) => {
      change({ ...state, own: state.own.map((o) => (o.key === key ? { ...o, said } : o)) });
    },
    remove: (key) => {
      change({ ...state, own: state.own.filter((o) => o.key !== key) });
    },
    left: proposals.filter((p) => lacking(of(p.n))).length + state.own.filter((o) => o.said.trim() === "").length,
    unreviewed: (tidy?.documents ?? []).filter((d) => !d.reviewed && taken.includes(d.id)).map((d) => d.name),
    makeRest: () => {
      const given = new Map(state.given);
      for (const { n } of proposals) if (of(n).answer === null) given.set(n, { ...of(n), answer: "make" });
      change({ ...state, given });
    },
    sending,
    problem,
    send: () => {
      setSending(true);
      setProblem(null);
      const answers = proposals.flatMap(({ n }) => {
        const { answer, ...rest } = of(n);
        return answer === null ? [] : [{ n, answer, ...rest, said: answer === "change" ? rest.said.trim() : "" }];
      });
      void answerTidy(
        id,
        answers,
        state.own.map(({ said, place }) => ({ said: said.trim(), places: [place] })),
      ).then((sent) => {
        setSending(false);
        if (!sent.ok) {
          setProblem(writeFailureMessage(sent, "send the answers"));
          return;
        }
        kept.delete(id);
        setState(nothing);
        onSent(sent.value);
      });
    },
  };
}
