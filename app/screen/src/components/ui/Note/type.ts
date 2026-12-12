import type { ComponentProps } from "react";

export type NoteProps = ComponentProps<"p"> & {
  tone?: "muted" | "error";
};
