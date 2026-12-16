import type { ComponentProps } from "react";

export type ButtonProps = ComponentProps<"button"> & {
  /** plain: a browser's own button; accent: filled with the accent color; danger: filled with red, for what can't be undone; outline: white with a gray edge, in the
   * accent color while aria-pressed. */
  tone?: "plain" | "accent" | "danger" | "outline";
};
