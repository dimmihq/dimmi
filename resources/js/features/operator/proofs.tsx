/*
 * The proof of a suggested fix: the lines that show the new text is
 * right, word for word, each under the name of where it stands.
 */
import type { OperatorProof } from "@/lib/api/operator";

export function Proofs({ proof }: { proof: OperatorProof[] }) {
  if (proof.length === 0) {
    return null;
  }
  return (
    <ul aria-label="Proof" className="flex flex-col gap-2">
      {proof.map((p) => (
        <li key={`${p.source}:${p.quote}`} className="flex flex-col gap-0.5 border-s-2 border-separator-border ps-2.5">
          <span className="text-caption-1-medium text-text-tertiary">Shown in {p.source}</span>
          <q className="line-clamp-4 break-words text-body-2-regular text-text-secondary">{p.quote}</q>
        </li>
      ))}
    </ul>
  );
}
