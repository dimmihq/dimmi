/*
 * What the workspace's keys turn on: each AI feature this install does,
 * whether it works now, on which key, and which key to add when it does
 * not.
 */
import {
  RiChatSmile2Line,
  RiImageLine,
  RiMusic2Line,
  RiPhoneLine,
  RiSearchLine,
  RiVideoLine,
  RiVoiceprintLine,
} from "@remixicon/react";
import type { ComponentType } from "react";

import { Chip } from "@/components/base/badges/chip";
import { Glyph, Item, Section } from "@/features/settings/layout";
import type { AgentView, AiFeature } from "@/lib/api/ai";

import { coverageLine, featureInfo } from "../features";

const icons: Record<AiFeature, ComponentType<{ className?: string }>> = {
  answers: RiChatSmile2Line,
  search: RiSearchLine,
  images: RiImageLine,
  voice: RiVoiceprintLine,
  music: RiMusic2Line,
  video: RiVideoLine,
  calls: RiPhoneLine,
};

export function CoverageSection({ view }: { view: AgentView }) {
  const rows = (view.coverage ?? []).filter((row) => row.feature in featureInfo);
  if (rows.length === 0) {
    return null;
  }

  return (
    <Section title="What your keys turn on" description="One OpenRouter key turns on everything here but voice calls.">
      {rows.map((row) => (
        <Item
          key={row.feature}
          mark={<Glyph icon={icons[row.feature]} />}
          title={featureInfo[row.feature].name}
          detail={coverageLine(row, view.keys, view.providers)}
        >
          <Chip variant="caption" color={row.on ? "lime" : "neutral"}>
            {row.on ? "On" : "Off"}
          </Chip>
        </Item>
      ))}
    </Section>
  );
}
