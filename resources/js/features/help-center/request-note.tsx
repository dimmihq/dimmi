/*
 * The line above an article under review: who asks for the change and
 * why, what proves it, and how many more requests wait after it.
 */
import { RiSparkling2Line } from "@remixicon/react";

import { emphasized } from "@/features/operator/emphasized";
import { Proofs } from "@/features/operator/proofs";

import type { ArticleRequest } from "./change-requests";

/*
 * RequestNote says, above the article, who asked for the change and why.
 */
export function RequestNote({ request, waiting }: { request: ArticleRequest | null; waiting: number }) {
  if (!request) {
    return null;
  }
  return (
    <div className="mx-auto mt-6 flex w-full max-w-[42.5rem] items-start gap-2.5 px-6">
      <RiSparkling2Line aria-hidden className="mt-0.5 size-4 shrink-0 text-foreground-icon-secondary" />
      <div className="flex min-w-0 flex-col gap-2">
        <p className="text-body-2-regular text-text-secondary">
          <span className="text-body-2-medium text-text-primary">Operator requests a change: </span>
          {emphasized(request.changeset.reason || request.changeset.title)}
          {request.fresh ? null : (
            <span className="text-text-tertiary">
              {" "}
              Struck-through lines go, green lines come in.
              {waiting > 1 ? ` ${waiting - 1} more request${waiting > 2 ? "s" : ""} after this one.` : ""}
            </span>
          )}
        </p>
        <Proofs proof={request.op.proof ?? []} />
      </div>
    </div>
  );
}
