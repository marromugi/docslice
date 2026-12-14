import type { ComponentProps } from "react";
import type { ExtraProps } from "react-markdown";

export type PreviewPictureProps = ComponentProps<"img"> & ExtraProps;

/** The URL of a picture page.md links to by a file name beside it. */
export type PageFiles = (name: string) => string;
