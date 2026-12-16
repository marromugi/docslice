import { useState } from "react";
import { answerLabel } from "@/lib/documents/answerLabel";
import type { Doubt } from "@/lib/documents/readPage";
import type { Reply } from "@/lib/documents/reply";
import { doubtAnswers } from "./doubtAnswers";
import type { UseDoubtCard } from "./type";

function sameAnswer(a: Reply | undefined, b: Reply): boolean {
  return a?.on === "answer" && b.on === "answer" && a.answer === b.answer && a.area === b.area && a.kind === b.kind;
}

/** A doubt's card: the answers it offers, which one the draft holds, and the note a person is writing beside it.
 * draft is what the draft holds for the doubt. */
export function useDoubtCard(doubt: Doubt, page: number, areas: readonly number[], draft: Reply | undefined, onAnswer: (reply: Reply) => void): UseDoubtCard {
  const [text, setText] = useState(draft?.on === "said" ? draft.said : "");
  const { buttons, kinds } = doubtAnswers(doubt, page, areas);
  const keptKind = kinds.find((k) => sameAnswer(draft, k.reply));
  return {
    answers: buttons.map(({ key, label, reply }) => ({
      key,
      label,
      pressed: sameAnswer(draft, reply),
      choose: () => {
        onAnswer(reply);
      },
    })),
    kinds: kinds.map(({ key, label }) => ({ value: key, label })),
    kind: keptKind?.key ?? "",
    chooseKind: (value) => {
      const chosen = kinds.find((k) => k.key === value);
      if (chosen !== undefined) onAnswer(chosen.reply);
    },
    text,
    write: setText,
    canKeep: text.trim() !== "" && !(draft?.on === "said" && draft.said === text.trim()),
    keep: () => {
      onAnswer({ on: "said", page, id: doubt.id, said: text.trim(), what: doubt.what });
    },
    drafted: draft === undefined ? null : draft.on === "answer" ? answerLabel(draft) : draft.on === "said" ? `Note: ${draft.said}` : null,
  };
}
