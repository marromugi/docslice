import type { Send } from "@/lib/documents/readFeedback";

export type SentLineProps = {
  sent: Send | null;
  problem: string | null;
  onClose: () => void;
};
