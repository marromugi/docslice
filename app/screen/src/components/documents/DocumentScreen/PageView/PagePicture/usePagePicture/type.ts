import type { SyntheticEvent } from "react";
import type { Frame } from "./placeFrames";

/** A frame, and whether its area is doubted and selected. */
export type ShownFrame = Frame & { doubted: boolean; selected: boolean };

export type UsePagePicture = {
  /** The frames to draw; none until the picture has loaded. */
  frames: ShownFrame[];
  /** The picture has loaded. */
  loaded: boolean;
  /** The picture couldn't be loaded. */
  failed: boolean;
  onLoad: (event: SyntheticEvent<HTMLImageElement>) => void;
  onError: () => void;
};
