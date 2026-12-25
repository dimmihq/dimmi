/*
 * The dialog that connects a product or changes one: its address, the
 * test account Operator signs in with, and whether Operator may save
 * things there. What few products need sits under More settings. Saving
 * keeps the product and closes; the page then signs in to test it. The
 * password is written only: left empty while changing, the stored one
 * stays.
 */
import { RiArrowDownSLine, RiErrorWarningLine } from "@remixicon/react";
import { type FormEvent, useId, useState } from "react";

import { Button } from "@/components/base/buttons/button";
import { Input } from "@/components/base/input/input";
import { Modal, ModalBody, ModalFooter, ModalHeader } from "@/components/base/modal/modal";
import { Switch } from "@/components/base/switch/switch";
import { Textarea } from "@/components/base/textarea/textarea";
import { createProductConnection, type ProductConnection, updateProductConnection } from "@/lib/api/products";
import { cx } from "@/utils/cx";

import {
  checkProduct,
  hasMore,
  type ProductProblems,
  type ProductValues,
  productBody,
  productRefusal,
  productValues,
} from "./product-values";

type FieldsProps = {
  values: ProductValues;
  problems: ProductProblems;
  onChange: (change: Partial<ProductValues>) => void;
};

function Account({ values, problems, stored, onChange }: FieldsProps & { stored: boolean }) {
  return (
    <fieldset className="flex flex-col gap-4 rounded-2xl bg-background-secondary-default p-3">
      <div className="flex flex-col gap-0.5">
        <legend className="float-left text-body-2-medium text-text-primary">Test account</legend>
        <p className="clear-both text-body-2-regular text-text-secondary">
          Use an account made for this, with sample data. What it shows ends up in your articles.
        </p>
      </div>
      <Input
        label="Email or username"
        inputDir="ltr"
        autoComplete="off"
        value={values.username}
        onChange={(username) => onChange({ username })}
        isInvalid={Boolean(problems.username)}
        errorMessage={problems.username}
      />
      <Input
        label="Password"
        type="password"
        inputDir="ltr"
        autoComplete="new-password"
        value={values.password}
        onChange={(password) => onChange({ password })}
        isInvalid={Boolean(problems.password)}
        errorMessage={problems.password}
        hint={stored ? "Leave empty to keep the stored one." : "Stored encrypted. The AI model never sees it."}
      />
    </fieldset>
  );
}

function Changes({ values, onChange }: Pick<FieldsProps, "values" | "onChange">) {
  const hint = useId();

  return (
    <div className="flex items-start justify-between gap-4 rounded-2xl bg-background-secondary-default p-3">
      <div className="flex min-w-0 flex-col gap-0.5">
        <span className="text-body-2-medium text-text-primary">Allow changes in this account</span>
        <p id={hint} className="text-body-2-regular text-text-secondary">
          Operator may fill in forms and save, to picture and film steps that only show after saving. It never deletes, pays,
          sends or invites. When off, it only looks.
        </p>
      </div>
      <Switch
        aria-label="Allow changes in this account"
        aria-describedby={hint}
        size="sm"
        isSelected={values.allowChanges}
        onChange={(allowChanges) => onChange({ allowChanges })}
      />
    </div>
  );
}

function More({ values, problems, onChange }: FieldsProps) {
  const [open, setOpen] = useState(hasMore(values));
  const shown = open || Boolean(problems.authenticator ?? problems.signIn ?? problems.instructions ?? problems.hosts);

  return (
    <div className="flex flex-col gap-4">
      <button
        type="button"
        aria-expanded={shown}
        onClick={() => setOpen(!shown)}
        className="flex items-center gap-1 self-start rounded-md text-body-2-medium text-text-secondary outline-none hover:text-text-primary focus-visible:ring-2 focus-visible:ring-border-focus-ring"
      >
        More settings
        <RiArrowDownSLine
          aria-hidden
          className={cx("size-4 transition-transform duration-150", shown && "rotate-180")}
        />
      </button>
      {shown ? (
        <>
          <Input
            label="Authenticator key"
            type="password"
            inputDir="ltr"
            autoComplete="off"
            value={values.authenticator}
            onChange={(authenticator) => onChange({ authenticator })}
            isInvalid={Boolean(problems.authenticator)}
            errorMessage={problems.authenticator}
            hint="Only if the account asks for a six-digit code. Your product shows this key beside the QR code."
          />
          <Input
            label="Sign-in page"
            type="url"
            inputDir="ltr"
            placeholder="https://app.example.com/login"
            hint="Only if the address above does not lead there."
            value={values.signIn}
            onChange={(signIn) => onChange({ signIn })}
            isInvalid={Boolean(problems.signIn)}
            errorMessage={problems.signIn}
          />
          <Input
            label="Other hosts"
            inputDir="ltr"
            placeholder="login.example.com"
            hint="Operator stays on your product's own host. Add others it needs, separated by commas."
            value={values.hosts}
            onChange={(hosts) => onChange({ hosts })}
            isInvalid={Boolean(problems.hosts)}
            errorMessage={problems.hosts}
          />
          <Textarea
            label="Notes for Operator"
            rows={3}
            maxLength={2000}
            placeholder="Pick the Acme workspace after signing in."
            value={values.instructions}
            onChange={(instructions) => onChange({ instructions })}
            isInvalid={Boolean(problems.instructions)}
            hint={problems.instructions}
          />
        </>
      ) : null}
    </div>
  );
}

function ProductForm({
  workspace,
  connection,
  onCancel,
  onSaved,
}: {
  workspace: string;
  connection?: ProductConnection;
  onCancel: () => void;
  onSaved: (saved: ProductConnection) => void;
}) {
  const [values, setValues] = useState(() => productValues(connection));
  const [problems, setProblems] = useState<ProductProblems>({});
  const [busy, setBusy] = useState(false);
  const stored = connection?.has_password ?? false;
  const set = (change: Partial<ProductValues>) => {
    setValues((before) => ({ ...before, ...change }));
    setProblems((before) => ({ ...before, ...Object.fromEntries(Object.keys(change).map((key) => [key, undefined])) }));
  };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    const missing = checkProduct(values, stored);
    setProblems(missing);
    if (Object.keys(missing).length > 0) {
      return;
    }
    setBusy(true);
    try {
      const body = productBody(values);
      onSaved(
        connection
          ? await updateProductConnection(workspace, connection.id, body)
          : await createProductConnection(workspace, body),
      );
    } catch (error) {
      setProblems(productRefusal(error));
    } finally {
      setBusy(false);
    }
  };

  return (
    <form className="contents" onSubmit={submit} noValidate>
      <ModalBody className="flex flex-col gap-5 pb-1">
        <Input
          label="Name"
          placeholder="Acme"
          value={values.name}
          onChange={(name) => set({ name })}
          isInvalid={Boolean(problems.name)}
          errorMessage={problems.name}
        />
        <Input
          label="Address"
          type="url"
          inputDir="ltr"
          placeholder="https://app.example.com"
          hint="Where your product opens in a browser."
          value={values.address}
          onChange={(address) => set({ address })}
          isInvalid={Boolean(problems.address)}
          errorMessage={problems.address}
        />
        <Account values={values} problems={problems} stored={stored} onChange={set} />
        <Changes values={values} onChange={set} />
        <More values={values} problems={problems} onChange={set} />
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
        <Button variant="secondary" onClick={onCancel} disabled={busy}>
          Cancel
        </Button>
        <Button type="submit" loading={busy}>
          {connection ? "Save" : "Connect product"}
        </Button>
      </ModalFooter>
    </form>
  );
}

/*
 * ProductModal connects a product, or changes the one it is given.
 */
export function ProductModal({
  workspace,
  isOpen,
  connection,
  onClose,
  onSaved,
}: {
  workspace: string;
  isOpen: boolean;
  connection?: ProductConnection;
  onClose: () => void;
  onSaved: (saved: ProductConnection) => void;
}) {
  return (
    <Modal
      isOpen={isOpen}
      onOpenChange={(open) => {
        if (!open) {
          onClose();
        }
      }}
      size="md"
      className="max-h-[calc(100dvh-3rem)]"
    >
      <ModalHeader
        title={connection ? `Change ${connection.name}` : "Connect your product"}
        description="Operator signs in here to take the screenshots your articles need."
      />
      <ProductForm workspace={workspace} connection={connection} onCancel={onClose} onSaved={onSaved} />
    </Modal>
  );
}
