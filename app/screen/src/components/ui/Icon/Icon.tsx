import type { IconProps } from "./type";

const paths = {
  comment: "M4 5h16v11H10l-4 4v-4H4z",
  block: "M4 6h16M4 10h16M4 14h16M4 18h9",
  page: "M6 3h8l4 4v14H6zM14 3v4h4",
  find: "M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14zM16 16l4.5 4.5",
  copy: "M9 9h11v11H9zM5 15H4V4h11v1",
  edit: "M4 20l1-4L16 5l3 3L8 19zM14 7l3 3",
  drop: "M5 7h14M10 4h4M7 7l1 13h8l1-13M10 11v5M14 11v5",
};

/** A small line drawing beside, or in place of, the words of a button. */
export function Icon({ name }: IconProps) {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" className="size-4 shrink-0 fill-none stroke-muted stroke-[1.7] [stroke-linecap:round] [stroke-linejoin:round]">
      <path d={paths[name]} />
    </svg>
  );
}
