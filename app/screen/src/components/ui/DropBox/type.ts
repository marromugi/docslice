import type { ComponentProps } from "react";

export type DropBoxProps = ComponentProps<"section"> & {
  tone?: "plain" | "highlighted";
};
