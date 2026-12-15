/** Where an area's frame sits on the picture, in percent of the picture's width and height. `stack` counts the frames
 * placed before it with the same top left corner, so its tag can stand beside theirs rather than under them. */
export type Frame = { n: number; kind: string; label: string; omitted: boolean; x: number; y: number; width: number; height: number; stack: number };
