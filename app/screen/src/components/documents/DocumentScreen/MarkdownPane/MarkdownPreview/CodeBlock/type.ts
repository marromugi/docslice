import type { ComponentProps } from "react";
import type { ExtraProps } from "react-markdown";

export type CodeBlockProps = ComponentProps<"pre"> & ExtraProps;
