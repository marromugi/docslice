import { expect, it } from "vitest";
import { allTakenBack } from "@/lib/documents/allTakenBack";
import type { KeptReply } from "@/lib/documents/readFeedback";
import type { AreasReply, Reply } from "@/lib/documents/reply";
import { areasInForce } from "./areasInForce";

const areas = (said: string, page = 1): AreasReply => ({ on: "areas", page, boxes: [{ kind: "flow", at: [0, 0, 1, 1], said }], said: "", ordered: false });
const kept = (id: number, reply: Reply, n: number | null): KeptReply => ({ id, target: "", reply, updatedAt: "", sent: n === null ? null : { n, at: "" } });

it("wants the draft's boxes, and the last sent while the draft has none", () => {
  const sent = [kept(1, areas("first"), 1), kept(2, areas("second"), 2)];
  expect(areasInForce(sent, 1)).toEqual({ draft: undefined, sent: sent[1], wanted: areas("second") });
  const draft = kept(3, areas("third"), null);
  expect(areasInForce([...sent, draft], 1)).toEqual({ draft, sent: sent[1], wanted: areas("third") });
  expect(areasInForce([draft], 1)).toEqual({ draft, sent: undefined, wanted: areas("third") });
});

it("looks at the page's areas only", () => {
  const others = [kept(1, areas("x", 2), 1), kept(2, { on: "flow", page: 1, flow: 2, said: "x" }, 1), kept(3, areas("y", 2), null)];
  expect(areasInForce(others, 1)).toEqual({ draft: undefined, sent: undefined, wanted: undefined });
});

it("wants nothing once all was taken back, in the draft or sent", () => {
  const first = kept(1, areas("first"), 1);
  const draft = kept(2, allTakenBack(1), null);
  expect(areasInForce([first, draft], 1)).toEqual({ draft, sent: first, wanted: undefined });
  expect(areasInForce([first, { ...draft, sent: { n: 2, at: "" } }], 1)).toEqual({ draft: undefined, sent: undefined, wanted: undefined });
});

it("takes the last draft, as one sent without the app's answer coming back still reads as a draft", () => {
  const replies = [kept(1, areas("sent, as it happens"), null), kept(2, areas("put after"), null)];
  expect(areasInForce(replies, 1).wanted).toEqual(areas("put after"));
});
