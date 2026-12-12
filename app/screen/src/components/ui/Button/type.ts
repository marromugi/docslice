import type { ComponentProps } from "react";

export type ButtonProps = ComponentProps<"button"> & {
  /** plain: a browser's own button; accent: filled with the accent color; outline: white with a gray edge, in the
   * accent color while aria-pressed. */
  tone?: "plain" | "accent" | "outline";
};
