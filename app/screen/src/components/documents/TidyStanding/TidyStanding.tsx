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
  const here = tidy.pages.filter((p) => document === undefined || p.document === document);
  const asked = here.filter((p) => p.answer?.answer === "change");
  // the folder's tidying has to be reviewed or done before the document can be tidied alone
  const nothing = (
    <a {...to} title="The tidying of its folder changed nothing in this document" className="text-[13px] whitespace-nowrap text-muted hover:underline">
      Nothing to review
    </a>
  );
  switch (tidy.state) {
    case "writing":
      return (
        <a {...to}>
          <Pill tone="accent">Tidying</Pill>
        </a>
      );
    case "review":
      return (
        <span className="inline-flex items-center gap-2">
          {here.length === 0 ? (
            nothing
          ) : (
            <a {...to} className="text-[13px] font-medium whitespace-nowrap text-accent hover:underline">
              Review {counted(here.length, "page")}
            </a>
          )}
          {begin}
        </span>
      );
    case "redoing":
      if (asked.length === 0) return nothing;
      return (
        <a {...to}>
          <Pill tone="accent">Changing {counted(asked.length, "page")}</Pill>
        </a>
      );
    case "finished":
      return (
        <span className="inline-flex items-center gap-2">
          <a {...to}>{here.some((p) => p.answer?.answer === "keep" || p.result === "made") ? <Pill tone="success">Tidied</Pill> : <Pill>Nothing changed</Pill>}</a>
          {begin}
        </span>
      );
    case "dropped":
      return begin;
  }
}
