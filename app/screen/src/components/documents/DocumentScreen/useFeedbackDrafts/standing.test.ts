// @vitest-environment jsdom
import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { usePageView } from "@/components/documents/DocumentScreen/PageView/usePageView";
import type { ReadState } from "@/hooks/documents/useRead";
import { takenBackWords } from "@/lib/documents/allTakenBack";
import type { Shown } from "@/lib/documents/draftItems";
import type { Page } from "@/lib/documents/readPage";
import type { DrawnBox } from "@/lib/documents/reply";
import { useFeedbackDrafts } from "./useFeedbackDrafts";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

type Body = { page: number; boxes: DrawnBox[]; said?: string; takenBack?: boolean };
type Kept = { id: number; target: string; reply: Body; updatedAt: string; sent: { n: number; at: string } | null };

const area = { n: 2, kind: "flow", label: "", box: [10, 20, 40, 25], pageMdLines: null, flow: false, omitted: false } satisfies Shown["areas"][number]["area"];
const areaBox: DrawnBox = { kind: "flow", at: [0.1, 0.4, 0.4, 0.5], said: "" };
const read: ReadState<Page> = { status: "loaded", value: { state: "built", n: 1, doubts: [], size: [100, 50], areas: [area], picture: true, markdown: "", markdownMark: null, handEdited: false, linesKept: true } };
const areas: Shown = { page: 1, size: [100, 50], areas: [{ area, box: areaBox }] };

/** The app's feedback routes, with one page's replies, which refuse what they are told to. */
function app() {
  const it = { kept: [] as Kept[], next: 1, sends: 0, refuse: false };
  vi.stubGlobal("fetch", (url: string, init: RequestInit | undefined) => {
    const method = init?.method ?? "GET";
    const answer = (status: number, body: unknown) => Promise.resolve(new Response(body === null ? null : JSON.stringify(body), { status }));
    const draft = it.kept.find((k) => k.sent === null);
    if (method === "GET") return answer(200, { replies: it.kept, sends: [] });
    if (it.refuse) return answer(500, "the disk is full");
    if (method === "DELETE") {
      it.kept = it.kept.filter((k) => k !== draft);
      return answer(204, null);
    }
    if (url.endsWith("/send")) {
      if (draft === undefined) return answer(409, "the draft is empty");
      draft.sent = { n: ++it.sends, at: "" };
      return answer(201, { send: { n: it.sends, at: "", file: "", line: "" }, replies: [draft] });
    }
    if (typeof init?.body !== "string") throw new Error("a reply was put without a body");
    const reply = JSON.parse(init.body) as Body;
    if (draft !== undefined) draft.reply = reply;
    else it.kept.push({ id: it.next++, target: "p1 areas", reply, updatedAt: "", sent: null });
    return answer(201, { reply: draft ?? it.kept.at(-1) });
  });
  return it;
}

/** The page's hooks as the detail screen puts them together. */
function usePage({ page }: { page: ReadState<Page> }) {
  const drafts = useFeedbackDrafts(7, 1, page.status === "loaded" ? areas : null);
  const view = usePageView({
    page,
    boxes: drafts.boxes,
    words: drafts.onPage,
    selectedArea: null,
    areaKinds: drafts.areaKinds,
    drafts,
    onDraw: drafts.draw,
    onChange: drafts.changeBox,
    onTakeOut: drafts.takeOutBox,
    onWords: drafts.sayOfPage,
    onAreaKind: drafts.setAreaKind,
    onTakeBackBoxes: drafts.takeBackBoxes,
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

type Stands = { boxes: DrawnBox[]; said: string };
const nothing: Stands = { boxes: [], said: "" };
const isNothing = (s: Stands) => s.boxes.length === 0 && s.said === "";

it("stands by what the person wrote, drew and took back, and sends that, whatever is refused between", async () => {
  const did: Record<string, number> = {};
  for (let seed = 1; seed <= 50; seed++) {
    const below = numbers(seed);
    const server = app();
    const { result, rerender, unmount } = renderHook<ReturnType<typeof usePage>, { page: ReadState<Page> }>(usePage, { initialProps: { page: read } });
    await act(settled);
    expect(result.current.drafts.ready).toBe(true);
    const steps: string[] = [];
    // What the person is owed: what stands on the page, what stood at the last send, and the field's words not yet added.
    let stands = nothing;
    let sent = nothing;
    let typed: string | null = null;
    let drawn = 0;
    for (let i = 0; i < 20; i++) {
      const refuse = below(4) === 0;
      server.refuse = refuse;
      /** Does one thing, after which next stands unless the app refused it. */
      const doing = async (name: string, act_: () => void, next: Stands) => {
        steps.push(refuse ? `${name} refused` : name);
        did[refuse ? "refused" : name] = (did[refuse ? "refused" : name] ?? 0) + 1;
        await act(async () => {
          act_();
          await settled();
        });
        if (refuse) return false;
        // The field keeps the words it was following once they are taken out.
        if (typed === null && stands.said !== "" && next.said === "") typed = stands.said;
        stands = next;
        return true;
      };
      const { drafts, view } = result.current;
      // Everything taken back, and not sent yet, is rare: half the time it is taken out again.
      const step = isNothing(stands) && !isNothing(sent) && below(2) === 0 ? 6 : below(9);
      if (step < 2) {
        typed = ["この二つは一つ", "x ", "", takenBackWords][below(4)] ?? "";
        steps.push(`write ${typed}`);
        const text = typed;
        act(() => {
          view.words.write(text);
        });
      } else if (step === 2 && view.words.canAdd) {
        if (await doing("add", view.words.add, { ...stands, said: view.words.text.trim() })) typed = null;
      } else if (step === 3) {
        const at: DrawnBox["at"] = [0, 0, 0.5, ++drawn / 100];
        await doing("draw", () => { view.draw(at); }, { ...stands, boxes: [...stands.boxes, { kind: "?", at, said: "" }] });
      } else if (step === 4) {
        const said = `note ${String(i)}`;
        const on = stands.boxes.findIndex((box) => box.kind === "flow");
        const boxes = on === -1 ? [...stands.boxes, { ...areaBox, said }] : stands.boxes.map((box, b) => (b === on ? { ...box, said } : box));
        await doing("note", () => { void drafts.note({ area, box: areaBox }, said); }, { ...stands, boxes });
      } else if (step === 5 && stands.boxes.length > 0) {
        await doing("take back boxes", view.takeBackBoxes, { ...stands, boxes: [] });
      } else if (step === 6) {
        const items = [...drafts.items, ...drafts.sentItems];
        const item = items[below(items.length || 1)];
        if (item === undefined) continue;
        const { note } = item.remove;
        const next = note === undefined ? sent : note === "page" ? { ...stands, said: "" } : { ...stands, boxes: stands.boxes.filter((_, b) => b !== note) };
        await doing(note === undefined ? "take out the taking back" : note === "page" ? "take out words" : "take out a box", () => { drafts.remove(item.remove); }, next);
      } else if (step === 7 && drafts.canSend) {
        if (await doing("send", drafts.send, stands)) {
          sent = stands;
          // The CLI keeps of the page what the last send held, and nothing else.
          const last = server.kept.at(-1)?.reply;
          expect([last?.boxes, last?.said ?? "", last?.takenBack ?? false], steps.join(", ")).toEqual(isNothing(stands) ? [[], takenBackWords, true] : [stands.boxes, stands.said, false]);
        }
      } else if (step === 8) {
        steps.push("read the page again");
        rerender({ page: { status: "loading" } });
        rerender({ page: read });
      }
      const now = result.current;
      const told = steps.join(", ");
      expect(now.drafts.boxes.map((b) => b.box), told).toEqual(stands.boxes);
      expect(now.drafts.onPage ?? "", told).toBe(stands.said);
      expect(now.view.words.text, told).toBe(typed ?? stands.said);
      expect(now.drafts.items.some((item) => item.remove.note === undefined), told).toBe(isNothing(stands) && !isNothing(sent));
      if (now.drafts.items.length === 0) expect(stands, told).toEqual(sent);
    }
    unmount();
  }
  for (const name of ["add", "draw", "note", "take back boxes", "take out words", "take out a box", "take out the taking back", "send", "refused"]) expect(did[name], name).toBeGreaterThan(5);
}, 30_000);
