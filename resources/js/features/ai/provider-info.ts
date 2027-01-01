/*
 * What the pages say about each provider: its name, the line under it
 * in the picker, and how its key is asked for.
 */

/*
 * ProviderInfo is what the pages say about a provider: its name, the
 * line under it in the picker, and where to find a key. The blurb has to
 * fit on one line of the picker, on a phone too.
 */
export interface ProviderInfo {
  name: string;
  blurb: string;
  keyLabel: string;
  keyPlaceholder: string;
}

export const providerInfo: Record<string, ProviderInfo> = {
  dimmi: {
    name: "dimmi",
    blurb: "Included with dimmi. No key needed.",
    keyLabel: "",
    keyPlaceholder: "",
  },
  anthropic: {
    name: "Anthropic",
    blurb: "Claude models.",
    keyLabel: "API key",
    keyPlaceholder: "sk-ant-…",
  },
  openai: {
    name: "OpenAI",
    blurb: "GPT models.",
    keyLabel: "API key",
    keyPlaceholder: "sk-…",
  },
  openrouter: {
    name: "OpenRouter",
    blurb: "One key for every model.",
    keyLabel: "API key",
    keyPlaceholder: "sk-or-…",
  },
  google: {
    name: "Google Gemini",
    blurb: "Gemini models.",
    keyLabel: "API key",
    keyPlaceholder: "Your Gemini API key",
  },
  meta: {
    name: "Meta Muse",
    blurb: "Muse models.",
    keyLabel: "API key",
    keyPlaceholder: "Your Meta API key",
  },
  fishaudio: {
    name: "Fish Audio",
    blurb: "Voices only.",
    keyLabel: "API key",
    keyPlaceholder: "Your Fish Audio API key",
  },
  chatgpt: {
    name: "ChatGPT subscription",
    blurb: "No API key needed.",
    keyLabel: "",
    keyPlaceholder: "",
  },
  engy: {
    name: "Engy",
    blurb: "Open-weight models, hosted for you.",
    keyLabel: "API key",
    keyPlaceholder: "engy-…",
  },
  openai_compatible: {
    name: "OpenAI-compatible",
    blurb: "Ollama, vLLM, or LiteLLM.",
    keyLabel: "API key (optional)",
    keyPlaceholder: "Leave empty if the server needs none",
  },
};

/*
 * retired names the providers no longer offered. A connection saved
 * before then keeps working, so its row still needs a name.
 */
const retired: Record<string, string> = {
  baseten: "Baseten",
  subq: "SubQ",
  thinkingmachines: "Thinking Machines",
};

/*
 * providerName is a provider's name, or its id when it is new to the
 * pages.
 */
export function providerName(provider: string): string {
  return providerInfo[provider]?.name ?? retired[provider] ?? provider;
}
