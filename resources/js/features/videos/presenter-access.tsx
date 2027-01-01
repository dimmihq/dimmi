/*
 * Turning presenters on and off. A presenter's clips run on the
 * workspace's own key, so turning them on first asks for one and tests
 * it. A server that brings a key of its own just turns them on.
 */
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { Switch } from "@/components/base/switch/switch";
import { toast } from "@/components/base/toast/toast";
import { refusal, useAgent } from "@/features/ai/use-agent";
import { Row, Section } from "@/features/settings/layout";
import { updateVideoSettings, type VideoSettingsView, videoSettingsKey } from "@/lib/api/videos";

import { clipKeys } from "./clip-keys";
import { TurnOnPresenters } from "./turn-on-presenters";

/* status says whether presenters work, on which key, or what is missing. */
function status(view: VideoSettingsView, key: string | undefined): string {
  if (view.presenters_available) {
    return key ? `Clips are made and billed on your ${key} key.` : "A person hosts your videos on camera.";
  }
  if (view.presenters_enabled && view.presenters_key_ready) {
    return "Presenters also need a key for pictures. Add an OpenAI or OpenRouter key under AI providers.";
  }
  if (view.presenters_enabled) {
    return "The key for your presenter's clips is missing or stopped working. Turn presenters on again to add one.";
  }

  return "A person hosts your videos on camera. You need your own OpenRouter or Meta Muse key.";
}

export function PresenterAccess({
  view,
  workspace,
  disabled,
}: {
  view: VideoSettingsView;
  workspace: string;
  disabled: boolean;
}) {
  const client = useQueryClient();
  const agent = useAgent();
  const [asking, setAsking] = useState(false);
  const keys = clipKeys(agent.view.data?.keys ?? []);
  const working = keys.find((key) => key.status === "valid");
  const turn = useMutation({
    mutationFn: (on: boolean) => updateVideoSettings(workspace, { presenters_enabled: on }),
    onSuccess: (saved) => client.setQueryData(videoSettingsKey(workspace), saved),
    onError: (error) => toast.error("That didn't save", { description: refusal(error, "Try again in a moment.") }),
  });
  const change = (on: boolean) => {
    if (on && (keys.length > 0 || !view.presenters_key_ready)) {
      setAsking(true);
      return;
    }
    turn.mutate(on);
  };

  return (
    <Section title="Presenters">
      <Row label="Put a presenter on camera" description={status(view, working?.name)}>
        <Switch
          aria-label="Put a presenter on camera"
          size="sm"
          isSelected={view.presenters_available}
          isDisabled={disabled || turn.isPending || agent.view.isPending}
          onChange={change}
        />
      </Row>
      {asking ? (
        <TurnOnPresenters
          workspace={workspace}
          keys={keys}
          providers={agent.view.data?.providers ?? []}
          canKeys={agent.canKeys}
          fee={view.presenter_video_fee_usd}
          onClose={() => setAsking(false)}
        />
      ) : null}
    </Section>
  );
}
