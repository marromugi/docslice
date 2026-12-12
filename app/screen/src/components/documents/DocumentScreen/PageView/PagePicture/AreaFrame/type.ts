import type { ShownFrame } from "@/components/documents/DocumentScreen/PageView/PagePicture/usePagePicture";

export type AreaFrameProps = {
  frame: ShownFrame;
  onSelect: (area: number) => void;
};
