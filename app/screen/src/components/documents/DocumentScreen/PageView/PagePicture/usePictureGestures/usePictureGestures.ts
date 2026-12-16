import type { KeyboardEvent, PointerEvent } from "react";
import { useEffect, useRef, useState } from "react";
import { linkLines } from "@/lib/documents/linkLines";
import { namedBoxes } from "@/lib/documents/namedBoxes";
import type { PageBox } from "@/lib/documents/pageBoxes";
import type { At, DrawnBox } from "@/lib/documents/reply";
import { type Grip, handles, reshape } from "@/lib/documents/reshape";
import { samePlace } from "@/lib/documents/samePlace";
import { targetAt } from "@/lib/documents/targetAt";
import { edgeSpeed } from "./edgeSpeed";
import { pinchStep } from "./pinchStep";
import { bigEnough, type Point, type Rect, toAt } from "./toAt";
import type { PictureGestures, UsePictureGestures } from "./type";

/** How far, in pixels, the pointer goes before a press becomes a drag: less is a click. */
const dragFrom = 4;
/** The smallest box, in pixels each way: a box drawn smaller is dropped, and a box resized stops there. */
const smallestPixels = 8;
/** How far an arrow key moves a box, as a fraction of the picture; with Shift, ten times as far. */
const step = 0.005;
const arrows: Record<string, [number, number]> = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };

/** What a drag on the stage does: draw a box, or move, resize or link the box at index, which was `was` when the drag
 * began. */
type What = { draw: true } | { index: number; was: DrawnBox; grip: Grip; start: At } | { index: number; was: DrawnBox; link: true };
/** from and to are on the stage, to place what is drawn; pressed is where the press was on the screen, to tell a drag
 * from a click even when the picture moves under a pointer that doesn't. */
type Drag = { pointer: number; pressed: Point; from: Point; to: Point; size: Rect; moved: boolean; what: What };

/** Where the pointer is on the stage now, in pixels from its top left, with the stage's size: read at every event, so
 * a picture scrolled or resized during the drag keeps the box under the pointer. */
function onStage(event: PointerEvent<HTMLElement>) {
  const { left, top, width, height } = event.currentTarget.getBoundingClientRect();
  return { point: { x: event.clientX - left, y: event.clientY - top }, size: { left: 0, top: 0, width, height } };
}

/** drag with its end moved to `to` on a stage now `size`: its start, on the stage, kept on the same point of the
 * picture when the picture was zoomed since. */
function follow(drag: Drag, to: Point, size: Rect): Drag {
  const x = drag.size.width <= 0 ? 1 : size.width / drag.size.width;
  const y = drag.size.height <= 0 ? 1 : size.height / drag.size.height;
  return { ...drag, from: { x: drag.from.x * x, y: drag.from.y * y }, to, size };
}

/** Whether at is far enough inside pane on the screen that a drag there scrolls nothing. */
function awayFromEdges(pane: HTMLElement | null, at: Point) {
  if (pane === null) return false;
  const box = pane.getBoundingClientRect();
  return edgeSpeed(at.x, box.left, box.left + pane.clientWidth) === 0 && edgeSpeed(at.y, box.top, box.top + pane.clientHeight) === 0;
}

/** The two fingers on the stage, by pointer; null while fewer or more are. */
function twoOf(touches: ReadonlyMap<number, Point>): [Point, Point] | null {
  const [a, b, ...more] = touches.values();
  return a === undefined || b === undefined || more.length > 0 ? null : [a, b];
}

/** What the press at event took hold of, by the data marks on the stage's elements: a link's line, a box's link knob,
 * a box's body or handle, or the picture itself (null). A mark the stage didn't write is a bug. */
function heldBy(event: PointerEvent<HTMLElement>): "line" | { index: number; grip: Grip | "link" } | null {
  if (!(event.target instanceof Element)) return null;
  if (event.target.closest("[data-line]") !== null) return "line";
  const box = event.target.closest<HTMLElement>("[data-box]")?.dataset.box;
  const grip = event.target.closest<HTMLElement>("[data-grip]")?.dataset.grip;
  if (box === undefined) return null;
  const index = Number(box);
  if (grip === "link" || grip === "move") return { index, grip };
  const handle = handles.find((h) => h === grip);
  if (handle === undefined) throw new Error(`box ${box} has a grip the stage doesn't know: ${String(grip)}`);
  return { index, grip: handle };
}

/** Whether a key went to the picture itself or to the box at index, not to an area's tag, a link or another box. */
function forBox(event: KeyboardEvent<HTMLElement>, index: number) {
  if (event.target === event.currentTarget) return true;
  return event.target instanceof Element && event.target.closest<HTMLElement>("[data-box]")?.dataset.box === String(index);
}

/** Whether the pointer at event has gone far enough on the screen from where it was pressed for the drag to be one. */
const farEnough = (drag: Drag, event: PointerEvent<HTMLElement>) => drag.moved || Math.hypot(event.clientX - drag.pressed.x, event.clientY - drag.pressed.y) >= dragFrom;
const smallest = (size: Rect) => ({ width: size.width <= 0 ? 0 : smallestPixels / size.width, height: size.height <= 0 ? 0 : smallestPixels / size.height });
const centre = ([left, top, width, height]: At): [number, number] => [left + width / 2, top + height / 2];
const holds = ([left, top, width, height]: At, [x, y]: [number, number]) => x >= left && x <= left + width && y >= top && y <= top + height;

/** Every drag and key on the page's picture. A drag over the picture draws a box, and a click there still selects
 * the area under it; a drag on a drawn box moves it, on one of its handles resizes it, and on its link knob links it
 * to the box or area it is dropped on (on the box itself, to nothing). Arrow keys move the selected box (with Alt,
 * its bottom right corner), Delete takes it out, and Escape stops a drag or lets the box go; keys from an area's tag,
 * a link or another box leave the selected box alone. A drag that comes near the edge of the pane scrolls it, faster
 * the nearer. A second finger ends the drag the first began, and two move and zoom the picture. A box moved stays where
 * it was put until the draft has it or refused it. A drag or key whose box was moved in the draft meanwhile, or
 * taken out, changes nothing. */
export function usePictureGestures(props: PictureGestures): UsePictureGestures {
  const { boxes, areas, loaded, selected, canDraw, canEdit, onDraw, onReshape, onLink, onSelect, onTakeOut, scroller, onZoom, onPan } = props;
  const [drag, setDrag] = useState<Drag | null>(null);
  const [settling, setSettling] = useState<{ index: number; was: DrawnBox; at: At; saving: boolean } | null>(null);
  // Set when a press ended a drag, or was taken by a box, so the click that follows selects no area beneath.
  const taken = useRef(false);
  // Where the drag's pointer is on the screen, the stage it is on, and whether it has been away from the pane's edges
  // since the press: a drag scrolls the pane only once it comes to an edge, not for being pressed near one.
  const pointer = useRef<{ at: Point; stage: HTMLElement; away: boolean } | null>(null);
  const touches = useRef(new Map<number, Point>());

  const dragging = drag?.moved === true;
  useEffect(() => {
    if (!dragging) return;
    let frame = requestAnimationFrame(function scroll() {
      frame = requestAnimationFrame(scroll);
      const pane = scroller();
      const held = pointer.current;
      if (pane === null || held?.away !== true) return;
      const box = pane.getBoundingClientRect();
      const left = pane.scrollLeft;
      const top = pane.scrollTop;
      pane.scrollLeft += edgeSpeed(held.at.x, box.left, box.left + pane.clientWidth);
      pane.scrollTop += edgeSpeed(held.at.y, box.top, box.top + pane.clientHeight);
      if (pane.scrollLeft === left && pane.scrollTop === top) return;
      const { left: x, top: y, width, height } = held.stage.getBoundingClientRect();
      setDrag((d) => (d === null ? null : follow(d, { x: held.at.x - x, y: held.at.y - y }, { left: 0, top: 0, width, height })));
    });
    return () => {
      cancelAnimationFrame(frame);
    };
  }, [dragging, scroller]);

  const reshaped = (d: Drag): { index: number; at: At } | null => {
    if (!("grip" in d.what) || !d.moved || d.size.width <= 0 || d.size.height <= 0) return null;
    const dx = (d.to.x - d.from.x) / d.size.width;
    const dy = (d.to.y - d.from.y) / d.size.height;
    return { index: d.what.index, at: reshape(d.what.start, d.what.grip, dx, dy, smallest(d.size)) };
  };
  const live = drag === null ? null : reshaped(drag);
  const shownAt = live ?? settling;

  /** Whether index still holds the box a drag or key began on: a drawn box where it was. Its kind, note or link may
   * have changed meanwhile, as a note left by the press that began the drag does. */
  const still = (index: number, was: DrawnBox) => {
    const now: PageBox | undefined = boxes[index];
    return now !== undefined && now.area === null && samePlace(now.box.at, was.at);
  };
  const placed = boxes
    .filter((b) => b.area === null)
    .map(({ index, letter, box, linkedTo }) => ({
      index,
      letter,
      kind: box.kind,
      said: box.said,
      at: shownAt?.index === index ? shownAt.at : box.at,
      ...(box.as === undefined || linkedTo === undefined ? {} : { as: box.as, to: linkedTo }),
    }));
  const atOf = (index: number) => placed.find((p) => p.index === index)?.at ?? null;
  const fractionOf = (d: Drag): [number, number] => [d.size.width <= 0 ? 0 : d.to.x / d.size.width, d.size.height <= 0 ? 0 : d.to.y / d.size.height];
  const linkFrom = drag !== null && "link" in drag.what ? atOf(drag.what.index) : null;
  const linkTarget = (d: Drag, index: number) => {
    const point = fractionOf(d);
    const own = atOf(index);
    if (own === null || holds(own, point)) return null;
    const others = placed.filter((p) => p.index !== index).map((p) => ({ to: p.letter, at: p.at }));
    return targetAt(point[0], point[1], others, areas);
  };

  const save = (index: number, was: DrawnBox, at: At) => {
    const one = { index, was, at, saving: true };
    setSettling(one);
    void onReshape(index, at).then(() => {
      setSettling((now) => (now === one ? null : now));
    });
  };

  /** Saves a box moved by the keys, or drops it when the box isn't the one selected and as it was any more. */
  const settle = () => {
    if (settling === null || settling.saving) return;
    if (settling.index === selected && still(settling.index, settling.was)) save(settling.index, settling.was, settling.at);
    else setSettling(null);
  };

  const stop = (event: { currentTarget: HTMLElement }, d: Drag) => {
    if (event.currentTarget.hasPointerCapture(d.pointer)) event.currentTarget.releasePointerCapture(d.pointer);
    setDrag(null);
  };

  return {
    placed,
    links: linkLines(
      placed,
      namedBoxes(boxes).map((b) => ({ to: b.letter, name: b.name, at: b.box.at })),
      areas,
    ),
    drawing: drag !== null && "draw" in drag.what && drag.moved ? toAt(drag.from, drag.to, drag.size) : null,
    linking:
      drag !== null && "link" in drag.what && linkFrom !== null ? { from: centre(linkFrom), end: fractionOf(drag), target: linkTarget(drag, drag.what.index) } : null,
    stage: {
      onPointerDown: (event) => {
        taken.current = false;
        if (event.pointerType === "touch") {
          touches.current.set(event.pointerId, { x: event.clientX, y: event.clientY });
          if (touches.current.size > 1) {
            // Every finger held by the stage, so each one's lifting reaches it wherever it is lifted; a finger the
            // browser no longer has was lifted where the stage didn't see it.
            for (const id of touches.current.keys()) {
              try {
                event.currentTarget.setPointerCapture(id);
              } catch (error) {
                if (!(error instanceof DOMException && error.name === "NotFoundError")) throw error;
                touches.current.delete(id);
              }
            }
            if (drag !== null) {
              setDrag(null);
              taken.current = true;
            }
            return;
          }
        }
        if (event.button !== 0 || drag !== null || !loaded) return;
        pointer.current = { at: { x: event.clientX, y: event.clientY }, stage: event.currentTarget, away: false };
        const held = heldBy(event);
        if (held === "line") return;
        const { point, size } = onStage(event);
        const pressed = { x: event.clientX, y: event.clientY };
        const start = held === null ? null : atOf(held.index);
        const was = held === null ? undefined : boxes[held.index]?.box;
        if (held === null || start === null || was === undefined) {
          if (canDraw) setDrag({ pointer: event.pointerId, pressed, from: point, to: point, size, moved: false, what: { draw: true } });
          return;
        }
        taken.current = true;
        onSelect(held.index);
        if (!canEdit) return;
        // Not let the browser drag the box's tag or select text under it; that also keeps it from focusing the stage.
        event.preventDefault();
        event.currentTarget.focus({ preventScroll: true });
        const what: What = held.grip === "link" ? { index: held.index, was, link: true } : { index: held.index, was, grip: held.grip, start };
        setDrag({ pointer: event.pointerId, pressed, from: point, to: point, size, moved: false, what });
      },
      onPointerMove: (event) => {
        const before = twoOf(touches.current);
        if (touches.current.has(event.pointerId)) touches.current.set(event.pointerId, { x: event.clientX, y: event.clientY });
        const after = twoOf(touches.current);
        if (before !== null && after !== null) {
          const { move, factor, at } = pinchStep(before, after);
          onPan(move);
          onZoom(factor, at);
          return;
        }
        if (drag?.pointer !== event.pointerId) return;
        const at = { x: event.clientX, y: event.clientY };
        pointer.current = { at, stage: event.currentTarget, away: pointer.current?.away === true || awayFromEdges(scroller(), at) };
        const { point, size } = onStage(event);
        const moved = farEnough(drag, event);
        if (moved && !drag.moved) {
          event.currentTarget.setPointerCapture(event.pointerId);
          // Focused for the keys; not scrolled, which would move the picture from under the pointer.
          event.currentTarget.focus({ preventScroll: true });
        }
        setDrag({ ...follow(drag, point, size), moved });
      },
      onPointerUp: (event) => {
        touches.current.delete(event.pointerId);
        if (drag?.pointer !== event.pointerId) return;
        stop(event, drag);
        const { point, size } = onStage(event);
        const done = { ...follow(drag, point, size), moved: farEnough(drag, event) };
        if (!done.moved) {
          if ("draw" in done.what) onSelect(null);
          return;
        }
        taken.current = true;
        const { what } = done;
        if ("draw" in what) {
          const at = toAt(done.from, done.to, done.size);
          if (bigEnough(at, done.size)) onDraw(at);
          return;
        }
        if (!still(what.index, what.was)) return;
        if ("link" in what) {
          const target = linkTarget(done, what.index);
          if (target !== null) onLink(what.index, target.to);
          return;
        }
        const result = reshaped(done);
        if (result !== null) save(result.index, what.was, result.at);
      },
      onPointerCancel: (event) => {
        touches.current.delete(event.pointerId);
        if (drag?.pointer === event.pointerId) setDrag(null);
      },
      onClickCapture: (event) => {
        if (!taken.current) return;
        taken.current = false;
        event.stopPropagation();
        event.preventDefault();
      },
      onKeyDown: (event) => {
        if (event.key === "Escape") {
          if (drag !== null) {
            stop(event, drag);
            // The click that ends the press stopped here selects nothing.
            taken.current = true;
          }
          else if (selected !== null && forBox(event, selected)) onSelect(null);
          else return;
          event.preventDefault();
          event.stopPropagation();
          return;
        }
        if (selected === null || drag !== null || !forBox(event, selected)) return;
        if (event.key === "Delete" || event.key === "Backspace") {
          event.preventDefault();
          if (canEdit) onTakeOut();
          return;
        }
        const arrow = arrows[event.key];
        if (arrow === undefined || event.metaKey || event.ctrlKey) return;
        event.preventDefault();
        const at = atOf(selected);
        const was = boxes[selected]?.box;
        if (!canEdit || at === null || was === undefined || settling?.saving === true) return;
        const { width, height } = event.currentTarget.getBoundingClientRect();
        const by = event.shiftKey ? step * 10 : step;
        const next = reshape(at, event.altKey ? "se" : "move", arrow[0] * by, arrow[1] * by, smallest({ left: 0, top: 0, width, height }));
        setSettling({ index: selected, was: settling?.index === selected ? settling.was : was, at: next, saving: false });
      },
      onKeyUp: (event) => {
        if (arrows[event.key] !== undefined) settle();
      },
      onBlur: (event) => {
        if (event.relatedTarget instanceof Node && event.currentTarget.contains(event.relatedTarget)) return;
        settle();
      },
    },
  };
}
