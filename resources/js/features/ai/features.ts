/*
 * What each AI feature is called and does, and how the providers page
 * says which key turns it on. The server decides what works; these are
 * only the words.
 */
import type { AiFeature, AiFeatureCoverage, AiProviderDescriptor, AiProviderKey } from "@/lib/api/ai";

import { providerName } from "./provider-info";

/*
 * FeatureInfo is a feature's name in the list and in a sentence, and
 * what it does.
 */
export interface FeatureInfo {
  name: string;
  word: string;
  does: string;
}

export const featureInfo: Record<AiFeature, FeatureInfo> = {
  answers: { name: "Answers", word: "answers", does: "Your agents and Operator write replies" },
  search: { name: "Smart search", word: "smart search", does: "Finds articles by meaning, beyond matching words" },
  images: { name: "Pictures", word: "pictures", does: "Makes and edits pictures" },
  voice: { name: "Voices", word: "voices", does: "Reads scripts aloud" },
  music: { name: "Music", word: "music", does: "Makes background music" },
  video: { name: "Video clips", word: "video clips", does: "Makes clips of a presenter" },
  calls: { name: "Voice calls", word: "voice calls", does: "Customers talk to your agent" },
};

/*
 * notOffered are the providers the picker never offers, or whose key
 * turns a feature on only after more setup, so no line suggests them.
 */
const notOffered = new Set(["dimmi", "engy", "openai_compatible"]);

/*
 * listOf joins names the way a sentence does: "a", "a or b", "a, b, or c".
 */
export function listOf(names: string[], word: "and" | "or"): string {
  if (names.length < 3) {
    return names.join(` ${word} `);
  }

  return `${names.slice(0, -1).join(", ")}, ${word} ${names.at(-1)}`;
}

/*
 * turnsOn says what a provider's key turns on, such as "Turns on answers
 * and smart search." It is empty for a provider that lists nothing.
 */
export function turnsOn(descriptor: Pick<AiProviderDescriptor, "features">): string {
  const words = (descriptor.features ?? []).map((feature) => featureInfo[feature]?.word ?? feature);

  return words.length > 0 ? `Turns on ${listOf(words, "and")}.` : "";
}

/*
 * suggestions names the providers whose key would turn a feature on.
 */
export function suggestions(feature: AiFeature, providers: AiProviderDescriptor[]): string[] {
  return providers
    .filter((p) => p.available && !notOffered.has(p.id) && p.auth_type !== "oauth" && p.features?.includes(feature))
    .map((p) => providerName(p.id));
}

/*
 * coverageLine is the line under a feature: what it does and on which
 * key, or which key to add.
 */
export function coverageLine(row: AiFeatureCoverage, keys: AiProviderKey[], providers: AiProviderDescriptor[]): string {
  const info = featureInfo[row.feature];
  if (row.on) {
    const key = keys.find((candidate) => candidate.id === row.key_id);
    const by = key ? `on your ${key.name} key` : "included with dimmi";
    return `${info.does} · ${by}`;
  }
  const names = suggestions(row.feature, providers);
  if (names.length === 0) {
    return info.does;
  }

  return names.length > 4 ? "Needs a key. Any provider works." : `Needs a key from ${listOf(names, "or")}.`;
}
