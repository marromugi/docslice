/** What an answer to a doubt says, in words: the option's number, a choice, or the answer as written. */
export function answerLabel({ answer, area, kind }: { answer: string; area?: number; kind?: string }): string {
  if (/^[1-9][0-9]*$/.test(answer)) return `Option ${answer}`;
  switch (answer) {
    case "accept":
      return "Keep it as it is";
    case "merge":
      return "Make the two areas one";
    case "drop":
      return "This area isn't needed";
    case "omit":
      return "Leave it out of the document";
    case "into":
      return area === undefined ? "Put it into an area" : `Put it into area ${String(area)}`;
    case "kind":
      return kind === undefined ? "Change the area's kind" : `Make the area's kind ${kind}`;
    default:
      return answer;
  }
}
