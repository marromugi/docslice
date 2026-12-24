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
  const here = tidy.proposals.filter((p) => document === undefined || p.places.some((place, i) => place.document === document && p.answer?.except.includes(i + 1) !== true));
  const taken = here.filter((p) => p.answer !== null && p.answer.answer !== "skip");
  // the folder's tidying has to be answered or done before the document can be tidied alone
  const nothing = (
    <a {...to} title="The tidying of its folder has nothing for this document" className="text-[13px] whitespace-nowrap text-muted hover:underline">
      Nothing to tidy
    </a>
  );
  switch (tidy.state) {
    case "looking":
      return (
        <a {...to}>
          <Pill tone="accent">Looking for proposals</Pill>
        </a>
      );
    case "proposed":
      if (here.length === 0) return nothing;
      return (
        <a {...to} className="text-[13px] font-medium whitespace-nowrap text-accent hover:underline">
          See {counted(here.length, "proposal")}
        </a>
      );
    case "making":
      if (taken.length === 0) return nothing;
      return (
        <a {...to}>
          <Pill tone="accent">Making {counted(taken.length, "change")}</Pill>
        </a>
      );
    case "finished":
      return (
        <span className="inline-flex items-center gap-2">
          <a {...to}>
            {taken.some((p) => p.result === "made") ? <Pill tone="success">Tidied</Pill> : <Pill>Nothing changed</Pill>}
          </a>
          {begin}
        </span>
      );
    case "dropped":
      return begin;
  }
}
