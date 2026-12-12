import { answerLabel } from "@/lib/documents/answerLabel";
import { areaKinds } from "@/lib/documents/areaKind";
import type { Doubt } from "@/lib/documents/readPage";
import type { Reply } from "@/lib/documents/reply";
import type { DoubtAnswer, DoubtAnswers } from "./type";

/** The answers a doubt on page takes, as questions.html offers them: a flow question's options by number; else each
 * choice, "into" once per area (the doubt's own, or every area of the page, areas, when it names none), and "kind"
 * once per kind. A choice with nothing to offer here (set, all) is left out. */
export function doubtAnswers(doubt: Doubt, page: number, areas: readonly number[]): DoubtAnswers {
  const answer = (fields: { answer: string; area?: number; kind?: string }): DoubtAnswer => {
    const reply: Reply = { on: "answer", page, id: doubt.id, ...fields };
    return { key: JSON.stringify(fields), label: answerLabel(fields), reply };
  };
  if (doubt.options !== null && doubt.options.length > 0) {
    return {
      buttons: doubt.options.map((option, k) => ({ ...answer({ answer: String(k + 1) }), label: `${String(k + 1)}. ${option.says}` })),
      kinds: [],
    };
  }
  const buttons: DoubtAnswer[] = [];
  const kinds: DoubtAnswer[] = [];
  for (const choice of doubt.choices) {
    switch (choice) {
      case "accept":
      case "merge":
      case "drop":
      case "omit":
        buttons.push(answer({ answer: choice }));
        break;
      case "into":
        for (const area of doubt.areas.length > 0 ? doubt.areas : areas) buttons.push(answer({ answer: "into", area }));
        break;
      case "kind":
        for (const kind of areaKinds) kinds.push({ ...answer({ answer: "kind", kind }), label: kind });
        break;
      default:
        break;
    }
  }
  return { buttons, kinds };
}
