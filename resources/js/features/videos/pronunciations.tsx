/*
 * The words a voice says wrong, each with how it should sound. Product
 * names and abbreviations are the usual ones.
 */
import { RiAddLine, RiCloseLine } from "@remixicon/react";
import { useState } from "react";

import { Button } from "@/components/base/buttons/button";
import { IconButton } from "@/components/base/buttons/icon-button";
import { Input } from "@/components/base/input/input";
import { Section } from "@/features/settings/layout";
import type { VideoPronunciation } from "@/lib/api/videos";

/* Each row keeps its own key, so deleting one leaves the others' text alone. */
interface Entry extends VideoPronunciation {
  key: string;
}

const MAX_WORDS = 100;

export function Pronunciations({
  words,
  disabled,
  onChange,
}: {
  words: VideoPronunciation[];
  disabled: boolean;
  onChange: (words: VideoPronunciation[]) => void;
}) {
  const [entries, setEntries] = useState<Entry[]>(() => words.map((word) => ({ ...word, key: crypto.randomUUID() })));
  const put = (next: Entry[]) => {
    setEntries(next);
    onChange(next.map(({ word, say }) => ({ word, say })));
  };
  const edit = (key: string, change: Partial<VideoPronunciation>) =>
    put(entries.map((entry) => (entry.key === key ? { ...entry, ...change } : entry)));

  return (
    <Section
      title="Words said your way"
      description="For names and abbreviations a voice gets wrong. Captions keep your spelling."
      action={
        disabled || entries.length >= MAX_WORDS ? undefined : (
          <Button
            variant="secondary"
            size="xs"
            leadingIcon={RiAddLine}
            onClick={() => put([...entries, { key: crypto.randomUUID(), word: "", say: "" }])}
          >
            Add word
          </Button>
        )
      }
    >
      {entries.length === 0 ? (
        <p className="py-3 pe-3 text-body-regular text-text-tertiary">
          Nothing here yet. For example, HMAC said as “H-mac”.
        </p>
      ) : (
        entries.map((entry) => (
          <div
            key={entry.key}
            className="flex items-center gap-2 border-separator-border border-b py-2 pe-2 last:border-b-0"
          >
            <Input
              aria-label="Word"
              size="small"
              value={entry.word}
              isDisabled={disabled}
              placeholder="HMAC"
              onChange={(word) => edit(entry.key, { word })}
              className="min-w-0 flex-1"
            />
            <span className="shrink-0 text-body-2-regular text-text-tertiary">said as</span>
            <Input
              aria-label={entry.word ? `How ${entry.word} sounds` : "How it sounds"}
              size="small"
              value={entry.say}
              isDisabled={disabled}
              placeholder="H-mac"
              onChange={(say) => edit(entry.key, { say })}
              className="min-w-0 flex-1"
            />
            {disabled ? null : (
              <IconButton
                aria-label={entry.word ? `Remove ${entry.word}` : "Remove word"}
                variant="quiet"
                size="small"
                icon={RiCloseLine}
                onClick={() => put(entries.filter((other) => other.key !== entry.key))}
              />
            )}
          </div>
        ))
      )}
    </Section>
  );
}
