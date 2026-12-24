import { expect, it } from "vitest";
import { parseTidy } from "./tidies";

const place = { document: 7, page: 1, words: ["受付"] };
const page = { n: 1, document: 7, page: 1, what: "題名を表の外に出した", look: [{ words: ["受付"], said: "見出しにした" }], compared: ["前に無かった言葉: 窓口"], answer: { n: 1, answer: "change", said: "戻す" }, result: "made", said: "" };
const tidy = { id: 3, folder: "帳票", wish: "", model: "haiku", state: "redoing", startedAt: "2026-12-24T03:00:00Z", documents: [], pages: [page], noticed: [{ ...place, said: "合わない" }] };

it("reads what the app sends", () => {
  expect(parseTidy(tidy)).toEqual({ ...tidy, startedAt: new Date(tidy.startedAt) });
  expect(parseTidy({ ...tidy, pages: [{ ...page, answer: null }] })?.pages[0]?.answer).toBeNull();
});

it.each([null, { ...tidy, state: "lost" }, { ...tidy, model: "gpt" }, { ...tidy, startedAt: "someday" }, { ...tidy, noticed: [place] }, { ...tidy, pages: [{ ...page, answer: { n: 1 } }] }, { ...tidy, pages: [{ ...page, look: [{ words: null, said: "" }] }] }])("refuses %j", (body) => {
  expect(parseTidy(body)).toBeUndefined();
});
