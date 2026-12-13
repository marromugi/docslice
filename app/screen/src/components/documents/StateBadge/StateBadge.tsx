import { Pill } from "@/components/ui/Pill";
import { badgeOf } from "./badgeOf";
import type { StateBadgeProps } from "./type";

/** Where the document's slicing stands, in a pill. */
export function StateBadge({ progress }: StateBadgeProps) {
  const badge = badgeOf(progress);
  return <Pill tone={badge.tone}>{badge.text}</Pill>;
}
