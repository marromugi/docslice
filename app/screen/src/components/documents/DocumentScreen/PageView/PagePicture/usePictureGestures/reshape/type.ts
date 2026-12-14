/** A handle on a box's side or corner, by the compass point it faces. */
export type Handle = "n" | "ne" | "e" | "se" | "s" | "sw" | "w" | "nw";

/** What a drag on a box takes hold of: the whole box, to move it, or one of its handles, to resize it. */
export type Grip = "move" | Handle;
