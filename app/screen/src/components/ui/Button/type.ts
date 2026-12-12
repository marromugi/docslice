import type { ComponentProps } from "react";

export type ButtonProps = ComponentProps<"button"> & {
  /** plain: a browser's own button; accent: filled with the accent color. */
  tone?: "plain" | "accent";
};
