import { isAllTakenBack } from "@/lib/documents/allTakenBack";
import type { KeptReply } from "@/lib/documents/readFeedback";
import type { AreasInForce, KeptAreas } from "./type";

function isAreas(kept: KeptReply): kept is KeptAreas {
  return kept.reply.on === "areas";
}

/** What stands over a page's areas. The CLI keeps one areas reply per page and drops the one before, so each is the
 * whole of what is wanted there, and the draft's is started from the last one sent. replies are in the order they were
 * first put, as the app answers them. One whose send the app made without its answer coming back still reads as a
 * draft here, so the draft is the last. */
export function areasInForce(replies: readonly KeptReply[], page: number): AreasInForce {
  const onPage = replies.filter(isAreas).filter((kept) => kept.reply.page === page);
  const draft = onPage.findLast((kept) => kept.sent === null);
  const lastSent = onPage.findLast((kept) => kept.sent !== null);
  const sent = lastSent === undefined || isAllTakenBack(lastSent.reply) ? undefined : lastSent;
  const latest = (draft ?? sent)?.reply;
  return { draft, sent, wanted: latest === undefined || isAllTakenBack(latest) ? undefined : latest };
}
