/*
 * Turning presenters on and off. A presenter's clips run on the
 * workspace's own key, so turning them on first tests the one it has, or
 * asks for one in the dialog that adds any provider. A server that brings
 * a key of its own just turns them on.
 */
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { Switch } from "@/components/base/switch/switch";
import { toast } from "@/components/base/toast/toast";
import { AddProviderModal } from "@/features/ai/providers/add-provider-modal";
import { refusal, useAgent } from "@/features/ai/use-agent";
import { Row, Section } from "@/features/settings/layout";
import { type AiProviderKey, aiKey, testAiKey } from "@/lib/api/ai";
import { updateVideoSettings, type VideoSettingsView, videoSettingsKey } from "@/lib/api/videos";

import { clipKeys, clipProviders, dollars } from "./clip-keys";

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
  const [adding, setAdding] = useState(false);
  const keys = clipKeys(agent.view.data?.keys ?? []);
  const working = keys.find((key) => key.status === "valid");
  const turn = useMutation({
    mutationFn: (on: boolean) => updateVideoSettings(workspace, { presenters_enabled: on }),
    onSuccess: (saved) => client.setQueryData(videoSettingsKey(workspace), saved),
    onError: (error) => toast.error("That didn't save", { description: refusal(error, "Try again in a moment.") }),
  });
  const test = useMutation({
    mutationFn: (key: AiProviderKey) => testAiKey(workspace, key.id),
    onSuccess: (key) => {
      if (key.status === "valid") {
        turn.mutate(true);
        return;
      }
      toast.error(`Your ${key.name} key didn't pass the test`, { description: "Add another one to use presenters." });
      setAdding(true);
    },
    onError: (error) => toast.error("Key not tested", { description: refusal(error, "Try again in a moment.") }),
    onSettled: () => client.invalidateQueries({ queryKey: aiKey(workspace) }),
  });
  const change = (on: boolean) => {
    const key = keys[0];
    if (!on || (view.presenters_key_ready && !key)) {
      turn.mutate(on);
    } else if (!agent.canKeys) {
      toast.error("Ask an admin", { description: "Only admins can add or test the key presenters need." });
    } else if (key) {
      test.mutate(key);
    } else {
      setAdding(true);
    }
  };
  const fee = view.presenter_video_fee_usd;

  return (
    <Section title="Presenters">
      <Row label="Put a presenter on camera" description={status(view, working?.name)}>
        <Switch
          aria-label="Put a presenter on camera"
          size="sm"
          isSelected={view.presenters_available}
          isDisabled={disabled || turn.isPending || test.isPending || agent.view.isPending}
          onChange={change}
        />
      </Row>
      <AddProviderModal
        workspace={workspace}
        providers={clipProviders.flatMap((id) => agent.view.data?.providers.find((each) => each.id === id) ?? [])}
        description={`Presenters need your own key.${fee > 0 ? ` dimmi adds ${dollars(fee)} for each recording.` : ""}`}
        isOpen={adding}
        onClose={() => setAdding(false)}
        onAdded={(key) => (key.status === "valid" ? turn.mutate(true) : undefined)}
      />
    </Section>
  );
}
