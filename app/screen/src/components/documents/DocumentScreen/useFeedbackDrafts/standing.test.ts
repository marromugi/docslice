// @vitest-environment jsdom
import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { usePageView } from "@/components/documents/DocumentScreen/PageView/usePageView";
import type { ReadState } from "@/hooks/documents/useRead";
import type { Page } from "@/lib/documents/readPage";
import type { At, WordsBox } from "@/lib/documents/reply";
import { useFeedbackDrafts } from "./useFeedbackDrafts";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

type Body = { page: number; said: string; boxes: WordsBox[] };
type Kept = { id: number; target: string; reply: Body; updatedAt: string };

const read: ReadState<Page> = {
  status: "loaded",
  value: { state: "built", n: 1, doubts: [], size: [100, 50], areas: [], picture: true, markdown: "", markdownMark: null, handEdited: false, textCheck: null, linesKept: true },
};

/** The app's feedback routes, with one page's draft, which refuse what they are told to. */
function app() {
  const it = { draft: null as Kept | null, sent: null as Body | null, next: 1, sends: 0, refuse: false };
  vi.stubGlobal("fetch", (url: string, init: RequestInit | undefined) => {
    const method = init?.method ?? "GET";
    const answer = (status: number, body: unknown) => Promise.resolve(new Response(body === null ? null : JSON.stringify(body), { status }));
    if (method === "GET") return answer(200, { replies: it.draft === null ? [] : [it.draft], sends: [] });
    if (it.refuse) return answer(500, "the disk is full");
    if (method === "DELETE") {
      it.draft = null;
      return answer(204, null);
    }
    if (url.endsWith("/send")) {
      if (it.draft === null) return answer(409, "the draft is empty");
      const replies = [it.draft];
      it.sent = it.draft.reply;
      it.draft = null;
      return answer(201, { send: { n: ++it.sends, at: "", file: "", line: "" }, replies });
    }
    if (typeof init?.body !== "string") throw new Error("a reply was put without a body");
    const reply = JSON.parse(init.body) as Body;
    it.draft = { id: it.draft?.id ?? it.next++, target: "p1 words", reply, updatedAt: "" };
    return answer(201, { reply: it.draft });
  });
  return it;
}

/** The page's hooks as the detail screen puts them together. */
function usePage() {
  const drafts = useFeedbackDrafts(7, 1);
  const view = usePageView({
    page: read,
    drafts,
    onDraw: drafts.draw,
    onReshape: drafts.reshapeBox,
    onComment: drafts.sayOfBox,
    onTakeOut: drafts.takeOutBox,
    onWords: drafts.sayOfPage,
  });
  return { drafts, view };
}

/** Numbers below n, the same ones for the same seed. */
function numbers(seed: number) {
  let state = seed;
  return (n: number) => {
    state = (Math.imul(state, 1664525) + 1013904223) >>> 0;
    return Math.floor((state / 2 ** 32) * n);
  };
}

/** Lets the app's answers arrive. */
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));

/** A box as the person is owed it: its comment in the draft, and the one being written, null when none is. */
type Box = WordsBox & { typed: string | null };

it("holds what the person wrote, drew and took out, and sends that, whatever is refused between", async () => {
  const did: Record<string, number> = {};
  for (let seed = 1; seed <= 50; seed++) {
    const below = numbers(seed);
    const server = app();
    const { result, unmount } = renderHook(usePage);
    await act(settled);
    expect(result.current.drafts.ready).toBe(true);
    const steps: string[] = [];
    let said = "";
    let typed: string | null = null;
    let boxes: Box[] = [];
    let selected: number | null = null;
    let places = 0;
    const place = (): At => [0, 0, 0.5, ++places / 100];
    for (let i = 0; i < 24; i++) {
      const refuse = below(4) === 0;
      server.refuse = refuse;
      /** Does one thing; resolves to whether the app took it. */
      const doing = async (name: string, act_: () => void) => {
        const counted = refuse ? "refused" : name;
        steps.push(refuse ? `${name} refused` : name);
        did[counted] = (did[counted] ?? 0) + 1;
        await act(async () => {
          act_();
          await settled();
        });
        return !refuse;
      };
      const { drafts, view } = result.current;
      const held = selected === null ? undefined : boxes[selected];
      const text = ["この二つは一つ", "x ", "", "表にする"][below(4)] ?? "";
      const step = below(10);
      if (step < 2) {
        steps.push(`write ${text}`);
        typed = text;
        act(() => {
          view.words.write(text);
        });
      } else if (step === 2 && view.words.canAdd) {
        const adding = view.words.text.trim();
        if (await doing("add", view.words.add)) {
          said = adding;
          typed = null;
        }
      } else if (step === 3) {
        const at = place();
        if (await doing("draw", () => { view.draw(at); })) {
          selected = boxes.length;
          boxes = [...boxes, { at, said: "", typed: null }];
        }
      } else if (step === 4 && boxes.length > 0) {
        const index = below(boxes.length);
        steps.push(`select ${String(index)}`);
        selected = index;
        act(() => {
          view.select(index);
        });
      } else if (step < 7 && held !== undefined && view.comment !== null) {
        steps.push(`comment ${text}`);
        held.typed = text;
        const { comment } = view;
        act(() => {
          comment.write(text);
        });
        if (step === 6 && text.trim() !== held.said && (await doing("keep", () => { result.current.view.comment?.keep(); }))) {
          held.said = text.trim();
          held.typed = null;
        }
      } else if (step === 7 && held !== undefined && selected !== null) {
        const [index, at] = [selected, place()];
        if (await doing("move", () => { void view.reshape(index, at); })) held.at = at;
      } else if (step === 8 && held !== undefined) {
        const index = selected;
        if (await doing("take out", view.takeOut)) boxes = boxes.filter((_, b) => b !== index);
        selected = null;
      } else if (step === 9 && drafts.canSend) {
        const owed = { page: 1, said, boxes: boxes.map(({ at, said }) => ({ at, said })) };
        if (await doing("send", drafts.send)) {
          expect(server.sent, steps.join(", ")).toEqual(owed);
          said = "";
          boxes = [];
          selected = null;
        }
      }
      const now = result.current;
      const told = steps.join(", ");
      expect(now.drafts.boxes.map(({ at, said }) => ({ at, said })), told).toEqual(boxes.map(({ at, said }) => ({ at, said })));
      expect(now.drafts.words ?? "", told).toBe(said);
      expect(now.view.words.text, told).toBe(typed ?? said);
      expect(now.view.selected?.index ?? null, told).toBe(selected);
      const on = selected === null ? undefined : boxes[selected];
      expect(now.view.comment?.text, told).toBe(on === undefined ? undefined : (on.typed ?? on.said));
      expect(now.drafts.items, told).toHaveLength(said === "" && boxes.length === 0 ? 0 : 1);
    }
    unmount();
  }
  for (const name of ["add", "draw", "keep", "move", "take out", "send", "refused"]) expect(did[name], name).toBeGreaterThan(5);
}, 30_000);
