import { expect, it } from "vitest";
import css from "@/styles.css?raw";
import { pill } from "./style";
import type { PillProps } from "./type";

const tones = ["neutral", "accent", "success", "warning", "danger"] as const satisfies readonly NonNullable<PillProps["tone"]>[];

/** The hex value of a color named in styles.css' @theme. */
function color(name: string): string {
  const found = new RegExp(`--color-${name}:\\s*(#[0-9a-f]{6});`, "i").exec(css);
  if (found?.[1] === undefined) throw new Error(`no hex color --color-${name} in styles.css`);
  return found[1];
}

/** Relative luminance, as WCAG 2 defines it. */
function luminance(hex: string): number {
  const [r, g, b] = [1, 3, 5].map((at) => {
    const c = parseInt(hex.slice(at, at + 2), 16) / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * (r ?? 0) + 0.7152 * (g ?? 0) + 0.0722 * (b ?? 0);
}

function contrast(a: string, b: string): number {
  const [high, low] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return ((high ?? 0) + 0.05) / ((low ?? 0) + 0.05);
}

it.each(tones)("writes the %s pill's words at a contrast of at least 4.5:1 to its ground", (tone) => {
  const classes = pill({ tone }).base().split(" ");
  const text = classes.find((c) => c.startsWith("text-") && !c.startsWith("text-xs"))?.slice("text-".length);
  const ground = classes.find((c) => c.startsWith("bg-"))?.slice("bg-".length);
  if (text === undefined || ground === undefined) throw new Error(`the ${tone} pill has no text or ground color: ${classes.join(" ")}`);
  expect(contrast(color(text), color(ground))).toBeGreaterThanOrEqual(4.5);
});
