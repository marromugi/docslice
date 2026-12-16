import type { ComponentProps } from "react";

export type FileIconProps = Omit<ComponentProps<"svg">, "children"> & {
  /** sheet: a grid of cells; slide: a wide screen on a stand; page: a sheet of paper with a folded corner; text: one with lines of writing; folder: a
   * folder with a tab. */
  shape: "sheet" | "slide" | "page" | "text" | "folder";
  /** What the icon stands for, read out in place of the picture. */
  "aria-label": string;
};
