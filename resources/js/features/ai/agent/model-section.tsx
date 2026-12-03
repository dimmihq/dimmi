/*
 * The model the agent writes with: the connection it goes through and
 * the model on it, each model with its price per million tokens and how
 * much it can read at once. Switching connections keeps the model when
 * the new one offers it, and otherwise picks the model suggested for
 * answers.
 */
import { Link } from "@tanstack/react-router";

import { Select, SelectItem } from "@/components/base/select/select";
import { Row, Section } from "@/features/settings/layout";
import type { AgentView, AiModelEntry, AiProviderKey } from "@/lib/api/ai";

import { type AgentChange, modelDetail, modelsFor, usableKeys } from "../format";
import { ModelLogo, ProviderLogo } from "../logos";
import { preferred } from "./options";

function ConnectionSelect({
  keys,
  value,
  disabled,
  onPick,
}: {
  keys: AiProviderKey[];
  value: string | null;
  disabled: boolean;
  onPick: (key: AiProviderKey) => void;
}) {
  return (
    <Select
      aria-label="Connection"
      size="sm"
      isDisabled={disabled}
      selectedKey={value}
      placeholder="Choose a connection"
      onSelectionChange={(id) => {
        const key = keys.find((k) => k.id === id);
        if (key) {
          onPick(key);
        }
      }}
      className="w-full sm:w-64"
      popoverClassName="w-72"
    >
      {keys.map((key) => (
        <SelectItem key={key.id} id={key.id} textValue={key.name}>
          <ProviderLogo provider={key.provider} size="xs" />
          <span className="truncate">{key.provider === "dimmi" ? "dimmi" : key.name}</span>
        </SelectItem>
      ))}
    </Select>
  );
}

/*
 * NoConnection stands in for the model pickers while the workspace has
 * no connection: built-in models show up on their own once the install
 * offers them, and until then a provider of the team's own does.
 */
export function NoConnection() {
  return (
    <Row
      label="No models yet"
      description="Add a provider of your own, or ask whoever runs dimmi to turn on its built-in models. They show up here."
    >
      <Link
        to="/d/settings/$section"
        params={{ section: "ai-providers" }}
        className="shrink-0 rounded-md text-body-2-medium text-text-primary outline-none hover:underline focus-visible:ring-2 focus-visible:ring-border-focus-ring"
      >
        Add a provider
      </Link>
    </Row>
  );
}

/*
 * ModelSelect picks a model, each shown with its price per million
 * tokens and how much it reads at once.
 */
export function ModelSelect({
  label,
  models,
  value,
  disabled,
  placeholder,
  onPick,
}: {
  label: string;
  models: AiModelEntry[];
  value: string | null;
  disabled: boolean;
  placeholder: string;
  onPick: (model: string) => void;
}) {
  return (
    <Select
      aria-label={label}
      size="sm"
      isDisabled={disabled || models.length === 0}
      selectedKey={value}
      placeholder={placeholder}
      onSelectionChange={(id) => (id ? onPick(String(id)) : undefined)}
      className="w-full sm:w-72"
      popoverClassName="w-88"
      popoverPlacement="bottom end"
      renderValue={({ selectedText, isPlaceholder }) =>
        isPlaceholder || !value ? placeholder : <ModelValue model={value} name={selectedText} />
      }
    >
      {models.map((model) => (
        <SelectItem key={model.id} id={model.id} textValue={model.display_name}>
          <ModelOption model={model} />
        </SelectItem>
      ))}
    </Select>
  );
}

/*
 * ModelOption is one model in a model picker: its maker's mark on the
 * line of its name, and under both how much it reads at once and its
 * price. Every model picker draws its rows with it.
 */
export function ModelOption({ model }: { model: AiModelEntry }) {
  const detail = modelDetail(model);

  return (
    <span className="flex min-w-0 flex-1 flex-col">
      <span className="flex min-w-0 items-center gap-2">
        <ModelLogo model={model.id} size="sm" />
        <span className="truncate text-body-2-medium text-text-primary">{model.display_name}</span>
      </span>
      {detail ? <span className="truncate ps-6 text-caption-1-regular text-text-tertiary">{detail}</span> : null}
    </span>
  );
}

/*
 * ModelValue is the picked model as a closed model picker shows it.
 */
export function ModelValue({ model, name }: { model: string; name: string }) {
  return (
    <>
      <ModelLogo model={model} size="xs" />
      <span className="truncate">{name}</span>
    </>
  );
}

export function ModelSection({
  view,
  canWrite,
  save,
}: {
  view: AgentView;
  canWrite: boolean;
  save: (change: AgentChange) => void;
}) {
  const { agent, catalog } = view;
  const keys = usableKeys(view.keys);
  const answerKey = keys.find((key) => key.id === agent.answer_key_id);
  const models = modelsFor(answerKey, catalog);
  const current = models.find((model) => model.id === agent.answer_model);

  if (keys.length === 0) {
    return (
      <Section title="Model" description="The model that writes the agent's answers.">
        <NoConnection />
      </Section>
    );
  }

  const pickKey = (key: AiProviderKey) => {
    const offered = modelsFor(key, catalog);
    const keep = offered.some((model) => model.id === agent.answer_model);
    const model = keep ? undefined : preferred(offered, "answer")?.id;
    save({ answer_key_id: key.id, ...(model ? { answer_model: model } : {}) });
  };

  return (
    <Section title="Model" description="The model that writes the agent's answers.">
      <Row label="Connection" description="Which provider the agent goes through.">
        <ConnectionSelect keys={keys} value={answerKey?.id ?? null} disabled={!canWrite} onPick={pickKey} />
      </Row>
      <Row
        label="Answer model"
        description={
          current && modelDetail(current) ? modelDetail(current) : "Larger models answer better and cost more."
        }
      >
        <ModelSelect
          label="Answer model"
          models={models}
          value={current?.id ?? null}
          disabled={!canWrite || !answerKey}
          placeholder={answerKey ? "Choose a model" : "Choose a connection first"}
          onPick={(answer_model) => save(answerKey ? { answer_key_id: answerKey.id, answer_model } : { answer_model })}
        />
      </Row>
    </Section>
  );
}
