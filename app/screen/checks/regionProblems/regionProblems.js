/**
 * What is wrong with how a screen's regions are laid out, each element child of `screen` being one region: a region
 * smaller than `limits` (`minWidths` sets the width for a region by its name), a region reaching past the window's
 * sides, two regions overlapping, and anything inside a region drawn outside it. Empty when nothing is wrong.
 *
 * It measures the page as laid out, so it runs in a browser (jsdom lays nothing out): paste this file without the
 * `export` word into the console of the open screen, then run
 * `regionProblems(document.querySelector("header").parentElement.parentElement, { minWidths: { Pages: 160 } })`.
 *
 * @param {Element} screen
 * @param {{ minWidth?: number, minHeight?: number, minWidths?: Record<string, number> }} [limits]
 * @returns {string[]}
 */
export function regionProblems(screen, { minWidth = 320, minHeight = 40, minWidths = {} } = {}) {
  const slack = 0.5;
  const windowWidth = screen.ownerDocument.documentElement.clientWidth;
  const view = screen.ownerDocument.defaultView;
  if (view === null) throw new Error("regionProblems needs a screen in a window");
  /** @typedef {{ left: number, top: number, right: number, bottom: number }} Box */
  /** @param {Box} a @param {Box} b @returns {Box} */
  const meet = (a, b) => ({ left: Math.max(a.left, b.left), top: Math.max(a.top, b.top), right: Math.min(a.right, b.right), bottom: Math.min(a.bottom, b.bottom) });
  /** @param {Box} r */
  const empty = (r) => r.right - r.left <= slack || r.bottom - r.top <= slack;
  /** @param {number} n */
  const px = (n) => String(Math.round(n));
  /** @param {Element} region */
  const nameOf = (region) => {
    const named = region.matches("[aria-label]") ? region : region.querySelector("header, nav, section, [aria-label]");
    return named?.getAttribute("aria-label") ?? named?.tagName.toLowerCase() ?? region.tagName.toLowerCase();
  };
  const regions = [...screen.children].map((element) => ({ element, name: nameOf(element), box: element.getBoundingClientRect() }));
  /** @type {string[]} */
  const problems = [];
  for (const { name, box } of regions) {
    const width = minWidths[name] ?? minWidth;
    if (box.width < width || box.height < minHeight) {
      problems.push(`${name} is ${px(box.width)}×${px(box.height)} px, smaller than ${px(width)}×${px(minHeight)}`);
    }
    if (box.left < -slack || box.right > windowWidth + slack) {
      problems.push(`${name} reaches past the window: ${px(box.left)} to ${px(box.right)} in a window ${px(windowWidth)} px wide`);
    }
  }
  regions.forEach((a, i) => {
    for (const b of regions.slice(i + 1)) {
      if (!empty(meet(a.box, b.box))) problems.push(`${a.name} and ${b.name} overlap`);
    }
  });
  for (const { element, name, box } of regions) {
    for (const inside of element.querySelectorAll("*")) {
      const drawn = inside.getBoundingClientRect();
      /** @type {Box} */
      let shown = { left: drawn.left, top: drawn.top, right: drawn.right, bottom: drawn.bottom };
      for (let up = inside.parentElement; up !== null && up !== element.parentElement; up = up.parentElement) {
        const style = view.getComputedStyle(up);
        const clip = up.getBoundingClientRect();
        if (style.overflowX !== "visible") shown = { ...shown, left: Math.max(shown.left, clip.left), right: Math.min(shown.right, clip.right) };
        if (style.overflowY !== "visible") shown = { ...shown, top: Math.max(shown.top, clip.top), bottom: Math.min(shown.bottom, clip.bottom) };
      }
      if (empty(shown)) continue;
      const out = shown.left < box.left - slack || shown.right > box.right + slack || shown.top < box.top - slack || shown.bottom > box.bottom + slack;
      if (out) {
        const what = inside.getAttribute("aria-label") ?? inside.textContent.trim().slice(0, 30);
        problems.push(`a ${inside.tagName.toLowerCase()} (${what}) in ${name} is drawn outside it`);
      }
    }
  }
  return problems;
}
