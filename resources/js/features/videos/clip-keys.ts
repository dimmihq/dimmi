/*
 * The providers that make clips of a presenter. The maker of the model
 * comes second in the list a teammate picks from, since an OpenRouter key
 * does more, and first when dimmi chooses which key to use.
 */
import type { AiProviderKey } from "@/lib/api/ai";

export const clipProviders = ["openrouter", "meta"] as const;

export type ClipProvider = (typeof clipProviders)[number];

/*
 * clipKeys are the workspace's keys that can make clips, in the order
 * dimmi tries them: those that passed their check, Meta's before
 * OpenRouter's.
 */
export function clipKeys(keys: AiProviderKey[]): AiProviderKey[] {
  const rank = (key: AiProviderKey) => (key.status === "valid" ? 0 : 2) + (key.provider === "meta" ? 0 : 1);

  return keys
    .filter((key) => clipProviders.some((provider) => provider === key.provider))
    .sort((a, b) => rank(a) - rank(b));
}

/* dollars writes a price, such as $0.50. */
export function dollars(amount: number): string {
  return new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" }).format(amount);
}
