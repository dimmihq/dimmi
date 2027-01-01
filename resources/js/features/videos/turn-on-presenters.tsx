/*
 * The dialog that turns presenters on: why it takes a key of one's own,
 * what is billed where, and a key from the two providers that have the
 * model. The key is tested first, and presenters go on only when it works.
 */
import { RiErrorWarningLine, RiExternalLinkLine, RiUserSmileLine } from "@remixicon/react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";

import { Button } from "@/components/base/buttons/button";
import { LinkButton } from "@/components/base/buttons/link-button";
import { Input } from "@/components/base/input/input";
import { Modal, ModalBody, ModalFooter, ModalHeader } from "@/components/base/modal/modal";
import { Radio, RadioGroup } from "@/components/base/radio/radio";
import { toast } from "@/components/base/toast/toast";
import { providerInfo, providerName } from "@/features/ai/provider-info";
import { type Problems, problemsOf } from "@/features/ai/providers/problems";
import { type AiProviderDescriptor, type AiProviderKey, aiKey, createAiKey, testAiKey } from "@/lib/api/ai";
import { updateVideoSettings, videoSettingsKey } from "@/lib/api/videos";

import { type ClipProvider, clipProviders, dollars } from "./clip-keys";

/* What the picker says about each provider here, where only clips matter. */
const about: Record<ClipProvider, string> = {
  openrouter: "Also covers the voice and the pictures.",
  meta: "Straight from the maker of Muse. For the clips only.",
};

function Costs({ fee }: { fee: number }) {
  return (
    <ul className="flex list-disc flex-col gap-1 ps-4 text-body-2-regular text-text-secondary">
      <li>Your provider bills the clips, at about 8 cents for each second on camera.</li>
      <li>dimmi bills the pictures and the voice at cost, unless your key covers them.</li>
      {fee > 0 ? <li>Each video with a presenter adds {dollars(fee)}, and so does each new recording of it.</li> : null}
    </ul>
  );
}

export function TurnOnPresenters({
  workspace,
  keys,
  providers,
  canKeys,
  fee,
  onClose,
}: {
  workspace: string;
  keys: AiProviderKey[];
  providers: AiProviderDescriptor[];
  canKeys: boolean;
  fee: number;
  onClose: () => void;
}) {
  const client = useQueryClient();
  /* A key's id, or the provider of a new one. */
  const [pick, setPick] = useState<string>(keys[0]?.id ?? clipProviders[0]);
  const [secret, setSecret] = useState("");
  const [problems, setProblems] = useState<Problems>({});
  const provider = clipProviders.find((each) => each === pick);
  const docs = providers.find((each) => each.id === provider)?.docs_url;

  const turnOn = useMutation({
    mutationFn: async () => {
      const key = provider
        ? await createAiKey(workspace, { provider, name: providerName(provider), api_key: secret.trim() })
        : await testAiKey(workspace, pick);
      if (key.status !== "valid") {
        /* A new key that could not be tested is kept, so it is picked from now on. */
        setPick(key.id);
        setSecret("");
        return { key, view: null };
      }

      return { key, view: await updateVideoSettings(workspace, { presenters_enabled: true }) };
    },
    onSuccess: ({ key, view }) => {
      if (!view) {
        setProblems({
          form:
            key.status === "invalid"
              ? `${providerName(key.provider)} refused this key. Use another one.`
              : `${providerName(key.provider)} couldn't be reached, so the key isn't tested yet. Try again in a moment.`,
        });
        return;
      }
      client.setQueryData(videoSettingsKey(workspace), view);
      toast.success("Presenters are on", { description: "Your key works. Pick who hosts your videos." });
      onClose();
    },
    onError: (error) => setProblems(problemsOf(error)),
    onSettled: () => client.invalidateQueries({ queryKey: aiKey(workspace) }),
  });
  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (provider && secret.trim() === "") {
      setProblems({ api_key: "Paste the API key." });
      return;
    }
    setProblems({});
    turnOn.mutate();
  };

  return (
    <Modal isOpen onOpenChange={(open) => (open ? undefined : onClose())} size="md">
      <form className="contents" onSubmit={submit} noValidate>
        <ModalHeader
          icon={RiUserSmileLine}
          title="Turn on presenters"
          description="Muse Video 2 films your presenter. To use it, bring your own key from OpenRouter or Meta."
        />
        <ModalBody className="flex flex-col gap-5 pb-1">
          <Costs fee={fee} />
          {canKeys ? (
            <RadioGroup
              aria-label="Key for the clips"
              value={pick}
              onChange={(next) => {
                setPick(next);
                setProblems({});
              }}
              isDisabled={turnOn.isPending}
            >
              {keys.map((key) => (
                <Radio key={key.id} value={key.id} size="sm">
                  <span className="flex min-w-0 flex-col">
                    <span className="text-body-regular text-text-primary">Your {key.name} key</span>
                    <span className="text-body-2-regular text-text-secondary">
                      {providerName(key.provider)}, already connected
                    </span>
                  </span>
                </Radio>
              ))}
              {clipProviders.map((each) => (
                <Radio key={each} value={each} size="sm">
                  <span className="flex min-w-0 flex-col">
                    <span className="text-body-regular text-text-primary">
                      {keys.length > 0 ? `New ${providerName(each)} key` : providerName(each)}
                    </span>
                    <span className="text-body-2-regular text-text-secondary">{about[each]}</span>
                  </span>
                </Radio>
              ))}
            </RadioGroup>
          ) : (
            <p className="text-body-regular text-text-secondary">Ask an admin to add the key and turn presenters on.</p>
          )}
          {canKeys && provider ? (
            <div className="flex flex-col gap-1.5">
              <Input
                label={`${providerName(provider)} API key`}
                placeholder={providerInfo[provider]?.keyPlaceholder}
                type="password"
                autoComplete="off"
                value={secret}
                onChange={setSecret}
                isInvalid={Boolean(problems.api_key)}
                errorMessage={problems.api_key}
                hint="Stored encrypted. It also shows under AI providers, where you can remove it."
              />
              {docs ? (
                <LinkButton
                  href={docs}
                  target="_blank"
                  rel="noopener noreferrer"
                  size="small"
                  trailingIcon={RiExternalLinkLine}
                  className="self-start"
                >
                  Get a key
                </LinkButton>
              ) : null}
            </div>
          ) : null}
          {problems.form ? (
            <p
              role="alert"
              className="flex items-start gap-2 rounded-xl bg-notification-error-background p-3 text-body-2-regular text-notification-error-foreground"
            >
              <RiErrorWarningLine aria-hidden className="mt-0.5 size-4 shrink-0" />
              <span>{problems.form}</span>
            </p>
          ) : null}
        </ModalBody>
        <ModalFooter>
          <Button variant="secondary" onClick={onClose} disabled={turnOn.isPending}>
            {canKeys ? "Cancel" : "Close"}
          </Button>
          {canKeys ? (
            <Button type="submit" loading={turnOn.isPending}>
              {turnOn.isPending ? "Testing the key…" : "Test & turn on"}
            </Button>
          ) : null}
        </ModalFooter>
      </form>
    </Modal>
  );
}
