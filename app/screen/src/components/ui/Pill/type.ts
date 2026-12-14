import type { ComponentProps } from "react";

export type PillProps = ComponentProps<"span"> & {
  tone?: "neutral" | "accent" | "success" | "warning" | "danger";
};
