import { StartTidy } from "@/components/documents/StartTidy";
import { Pill } from "@/components/ui/Pill";
import { useRoute } from "@/hooks/common/useRoute";
import type { TidyStandingProps } from "./type";

const counted = (n: number, what: string) => `${String(n)} ${what}${n === 1 ? "" : "s"}`;

/** Where the tidying of a folder or a document stands, linked to its page, or the button that starts one. */
export function TidyStanding({ tidy, document, start, ...starting }: TidyStandingProps) {
  const { link } = useRoute();
  const begin = <StartTidy {...starting} label={start} />;
  if (tidy === undefined) return begin;
  const to = link({ screen: "tidy", id: tidy.id });
  const here = tidy.proposals.filter((p) => document === undefined || p.places.some((place) => place.document === document));
  switch (tidy.state) {
    case "looking":
      return (
        <a {...to}>
          <Pill tone="accent">Looking for proposals</Pill>
        </a>
      );
    case "proposed":
      return (
        <a {...to} className="text-[13px] font-medium whitespace-nowrap text-accent hover:underline">
          See {counted(here.length, "proposal")}
        </a>
      );
    case "making":
      return (
        <a {...to}>
          <Pill tone="accent">Making {counted(here.filter((p) => p.answer?.answer !== "skip").length, "change")}</Pill>
        </a>
      );
    case "finished":
      return (
        <span className="inline-flex items-center gap-2">
          <a {...to}>
            <Pill tone="success">Tidied</Pill>
          </a>
          {begin}
        </span>
      );
    case "dropped":
      return begin;
  }
}
