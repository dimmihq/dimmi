/*
 * The line above an article that says when Operator last checked its
 * facts and what came of it. An article never checked has none.
 */
import { RiErrorWarningLine, RiQuestionLine, RiShieldCheckLine } from "@remixicon/react";

import type { FactCheck } from "@/lib/api/help-centers";
import { formatRelative } from "@/lib/i18n/format";

/*
 * factLine is a check in words.
 */
function factLine(check: FactCheck): string {
  if (check.outdated) {
    return "The text changed since, so it is checked again soon.";
  }
  if (check.result === "wrong") {
    return "Something was wrong. Operator suggested a fix.";
  }
  if (check.result === "unsure") {
    return "Nothing it read could prove or disprove this article.";
  }
  return "Everything Operator could check was right.";
}

export function FactNote({ check }: { check: FactCheck | null }) {
  if (!check) {
    return null;
  }
  const Icon =
    check.result === "right" ? RiShieldCheckLine : check.result === "wrong" ? RiErrorWarningLine : RiQuestionLine;
  return (
    <div className="mx-auto mt-6 flex w-full max-w-[42.5rem] items-start gap-2 px-6 text-caption-1-regular text-text-tertiary">
      <Icon aria-hidden className="size-4 shrink-0 text-foreground-icon-secondary" />
      <p className="min-w-0">
        <span className="text-caption-1-medium text-text-secondary">
          Last fact check: {formatRelative(check.checked_at)}.
        </span>{" "}
        {factLine(check)}
      </p>
    </div>
  );
}
