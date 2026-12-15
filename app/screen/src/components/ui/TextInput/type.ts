import type { ComponentProps } from "react";

export type TextInputProps = Omit<ComponentProps<"input">, "type">;
