import type { ShownFrame } from "../usePagePicture";

export type AreaFrameProps = {
  frame: ShownFrame;
  onSelect: (area: number) => void;
};
