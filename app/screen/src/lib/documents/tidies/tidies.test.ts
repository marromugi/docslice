import { expect, it } from "vitest";
import { parseTidy } from "./tidies";

const place = { document: 7, page: 1, words: ["受付"] };
const proposal = { n: 1, what: "見出しにする", why: "題名なので", note: "", example: "## 受付", options: [{ name: "HTML", note: "", example: "" }], places: [place], own: false, answer: { n: 1, answer: "make", option: 1, except: null, said: "" }, result: "made", said: "" };
const tidy = { id: 3, folder: "帳票", wish: "", state: "making", startedAt: "2026-12-24T03:00:00Z", documents: [], proposals: [proposal], noticed: [{ ...place, said: "合わない" }] };

it("reads what the app sends", () => {
  expect(parseTidy(tidy)).toEqual({ ...tidy, startedAt: new Date(tidy.startedAt), proposals: [{ ...proposal, answer: { ...proposal.answer, except: [] } }] });
  expect(parseTidy({ ...tidy, proposals: [{ ...proposal, answer: null }] })?.proposals[0]?.answer).toBeNull();
});

it.each([null, { ...tidy, state: "lost" }, { ...tidy, startedAt: "someday" }, { ...tidy, noticed: [place] }, { ...tidy, proposals: [{ ...proposal, answer: { n: 1 } }] }, { ...tidy, proposals: [{ ...proposal, places: [{ ...place, words: null }] }] }])("refuses %j", (body) => {
  expect(parseTidy(body)).toBeUndefined();
});
