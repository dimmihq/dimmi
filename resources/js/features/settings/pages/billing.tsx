/*
 * The workspace's billing on dimmi Cloud: the card invoices are charged
 * to, the currency it is billed in, and the details its invoices print.
 *
 * A card is saved with a card check on the payment gateway's hosted
 * checkout: a small charge, refunded once the card is verified. The
 * checkout sends the teammate back here with a reference, and the page
 * confirms the check on its own. The currency and invoice details wait
 * in a draft until Save in the bar at the bottom is pressed; Discard puts
 * them back. Only those who may manage billing see working controls.
 */
import { RiBankCardLine, RiFileList3Line, RiMoneyDollarCircleLine, RiWallet3Line } from "@remixicon/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useBlocker } from "@tanstack/react-router";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/components/base/buttons/button";
import { ComboBox, ComboBoxItem } from "@/components/base/combobox/combobox";
import { Input } from "@/components/base/input/input";
import { AlertDialog } from "@/components/base/modal/modal";
import { RadioGroup } from "@/components/base/radio/radio";
import { RadioCard } from "@/components/base/radio/radio-card";
import { Textarea } from "@/components/base/textarea/textarea";
import { toast } from "@/components/base/toast/toast";
import {
  type BillingAccount,
  type BillingCard,
  type BillingChange,
  type BillingCurrency,
  billingInvoicesQuery,
  billingKey,
  billingQuery,
  confirmCardCheck,
  formatMoney,
  formatMonth,
  invoiceLabel,
  makeCardDefault,
  removeCard,
  startCardCheck,
  updateBilling,
} from "@/lib/api/billing";
import { ApiError } from "@/lib/api/client";
import { callerQuery } from "@/lib/api/workspace";
import { openCheckout } from "@/lib/billing-checkout";
import { type Country, countries } from "@/lib/countries";

import { Empty, Glyph, Item, Row, RowsSkeleton, Section, SettingsPage } from "../layout";
import { PoweredBy } from "../powered-by";
import { rowLink } from "../row-link";
import { SaveBar } from "../save-bar";
import { failureText } from "../teams";
import { useAccount } from "../use-account";

type Editable = Required<BillingChange>;

/*
 * editable reads what the page lets a teammate change from the account.
 */
function editable(account: BillingAccount): Editable {
  return {
    currency: account.currency,
    billing_email: account.billing_email ?? "",
    legal_name: account.legal_name,
    address: account.address,
    country: account.country,
    tax_id: account.tax_id,
  };
}

/*
 * useBillingDraft holds the changes not saved yet. A field set back to
 * its saved value drops out, so Save sends only what differs.
 */
function useBillingDraft(workspace: string, account: BillingAccount | undefined) {
  const client = useQueryClient();
  const [pending, setPending] = useState<Partial<Editable>>({});
  const saved = account ? editable(account) : null;
  const save = useMutation({
    mutationFn: () => updateBilling(workspace, pending),
    onSuccess: (next) => {
      client.setQueryData(billingKey(workspace), next);
      setPending({});
      toast.success("Billing saved");
    },
  });

  return {
    shown: saved ? { ...saved, ...pending } : null,
    dirty: Object.keys(pending).length > 0,
    save,
    set: <K extends keyof Editable>(key: K, value: Editable[K]) =>
      setPending(({ [key]: _, ...rest }) => (saved && saved[key] === value ? rest : { ...rest, [key]: value })),
    discard: () => {
      save.reset();
      setPending({});
    },
  };
}

type BillingDraft = ReturnType<typeof useBillingDraft>;

/*
 * useReturnFromCheckout confirms the card check the checkout sent the
 * teammate back with, once, then takes the reference out of the address.
 */
function useConfirmCardCheck(workspace: string) {
  const client = useQueryClient();
  const started = useRef(false);
  const confirm = useMutation({
    mutationFn: (reference: string) => confirmCardCheck(workspace, reference),
    onSuccess: (account) => {
      client.setQueryData(billingKey(workspace), account);
      if (account.cards.length > 0) {
        toast.success("Card saved. The check is on its way back to your card.");
      } else {
        toast.error("The payment didn't go through, so no card was saved.");
      }
    },
    onError: (error) => toast.error(failureText(error)),
  });

  useEffect(() => {
    if (started.current) {
      return;
    }
    const search = new URLSearchParams(window.location.search);
    const reference = search.get("reference") ?? search.get("trxref");
    if (!reference) {
      return;
    }
    started.current = true;
    search.delete("reference");
    search.delete("trxref");
    const rest = search.toString();
    window.history.replaceState(null, "", window.location.pathname + (rest ? `?${rest}` : ""));
    confirm.mutate(reference);
  }, [confirm]);

  return confirm;
}

function cardTitle(card: BillingCard): string {
  const brand = card.brand ? card.brand.charAt(0).toUpperCase() + card.brand.slice(1) : "Card";

  return `${brand} ending ${card.last4}`;
}

function cardDetail(card: BillingCard): string {
  const parts = [`Expires ${card.exp_month}/${card.exp_year.slice(-2)}`];
  if (card.bank) {
    parts.push(card.bank);
  }
  if (card.is_default) {
    parts.push("Charged first");
  }

  return parts.join(" · ");
}

function PaymentMethod({
  account,
  canManage,
  confirming,
  onPaid,
}: {
  account: BillingAccount;
  canManage: boolean;
  confirming: boolean;
  onPaid: (reference: string) => void;
}) {
  const workspace = useAccount().workspace.id;
  const open = useMutation({
    mutationFn: async () => {
      const checkout = await startCardCheck(workspace);
      await openCheckout(checkout, { onPaid, onClosed: () => undefined });
    },
    onError: (error) => toast.error(failureText(error)),
  });
  const client = useQueryClient();
  const keep = (next: BillingAccount) => client.setQueryData(billingKey(workspace), next);
  const makeDefault = useMutation({
    mutationFn: (card: string) => makeCardDefault(workspace, card),
    onSuccess: (next) => {
      keep(next);
      toast.success("Invoices now go to this card first");
    },
    onError: (error) => toast.error(failureText(error)),
  });
  const remove = useMutation({
    mutationFn: (card: string) => removeCard(workspace, card),
    onSuccess: (next) => {
      keep(next);
      toast.success("Card removed");
    },
    onError: (error) => toast.error(failureText(error)),
  });
  const [removing, setRemoving] = useState<BillingCard | null>(null);
  const button = canManage ? (
    <Button size="small" variant="secondary" loading={open.isPending || confirming} onClick={() => open.mutate()}>
      Add card
    </Button>
  ) : null;

  return (
    <Section
      title="Payment methods"
      description="Invoices go to the default card first, then the others in turn. Adding a card makes a small charge to check it, refunded straight away."
      action={account.cards.length > 0 ? button : null}
    >
      {account.cards.length === 0 ? (
        <Empty action={button}>{confirming ? "Saving your card…" : "No card yet"}</Empty>
      ) : (
        account.cards.map((card) => (
          <Item key={card.id} mark={<Glyph icon={RiBankCardLine} />} title={cardTitle(card)} detail={cardDetail(card)}>
            {canManage && !card.is_default ? (
              <Button
                size="small"
                variant="tertiary"
                loading={makeDefault.isPending && makeDefault.variables === card.id}
                onClick={() => makeDefault.mutate(card.id)}
              >
                Make default
              </Button>
            ) : null}
            {canManage && account.cards.length > 1 ? (
              <Button size="small" variant="tertiary" onClick={() => setRemoving(card)}>
                Remove
              </Button>
            ) : null}
          </Item>
        ))
      )}
      <PoweredBy gateway={account.gateway} />
      <AlertDialog
        isOpen={removing !== null}
        onOpenChange={(isOpen) => !isOpen && setRemoving(null)}
        title={removing ? `Remove ${cardTitle(removing)}?` : "Remove this card?"}
        description={
          removing?.is_default
            ? "Invoices will go to your next card first. You can add this card again later."
            : "Invoices will no longer try this card. You can add it again later."
        }
        confirmLabel="Remove"
        onConfirm={() => {
          if (removing) {
            remove.mutate(removing.id);
          }
          setRemoving(null);
        }}
      />
    </Section>
  );
}

const currencies: { value: BillingCurrency; title: string; description: string; icon: typeof RiWallet3Line }[] = [
  {
    value: "USD",
    title: "US dollars",
    description: "Prices from 15¢ an AI conversation.",
    icon: RiMoneyDollarCircleLine,
  },
  {
    value: "NGN",
    title: "Naira",
    description: "Prices from ₦100 an AI conversation, for teams in Nigeria.",
    icon: RiWallet3Line,
  },
];

function Currency({ draft, canManage }: { draft: BillingDraft; canManage: boolean }) {
  const shown = draft.shown;
  if (!shown) {
    return null;
  }

  return (
    <Section title="Currency" description="Invoices and card checks are in this currency." bare>
      <RadioGroup
        aria-label="Currency"
        value={shown.currency}
        isDisabled={!canManage}
        onChange={(value) => draft.set("currency", value as BillingCurrency)}
      >
        {currencies.map((currency) => (
          <RadioCard
            key={currency.value}
            value={currency.value}
            icon={currency.icon}
            title={currency.title}
            description={currency.description}
          />
        ))}
      </RadioGroup>
    </Section>
  );
}

/*
 * Standing warns when an invoice is overdue or the workspace is suspended
 * for one, and says what brings it back.
 */
function Standing({ account }: { account: BillingAccount }) {
  if (account.card_required_at && account.status === "free") {
    return (
      <Section title="Add a card">
        <Row
          label="This workspace now uses paid features, so it needs a card."
          description={
            account.ai_paused_at
              ? "Your free start is over. Until you add a card, your AI agent doesn't answer and the dashboard shows only this page. Customers can still write to you."
              : "Until one is added, the dashboard shows only this page. Your messenger, AI agent and automations keep running."
          }
        />
      </Section>
    );
  }

  if (account.status !== "past_due" && account.status !== "suspended") {
    return null;
  }

  const suspended = account.status === "suspended";

  return (
    <Section title={suspended ? "Workspace suspended" : "Payment overdue"}>
      <Row
        label={suspended ? "An invoice stayed unpaid, so this workspace is suspended." : "An invoice is past due."}
        description={
          suspended
            ? "Your team can read but not change anything, and new messages wait. Paying brings everything back at once."
            : "Every card was declined. We keep trying for 15 days, then suspend the workspace. Add a card that works or pay the invoice below."
        }
      />
    </Section>
  );
}

function Invoices() {
  const workspace = useAccount().workspace.id;
  const { data, isPending } = useQuery(billingInvoicesQuery(workspace));

  return (
    <Section
      title="Invoices"
      description="On the 1st we charge the plan for the month ahead, and anything past it from the month before."
    >
      {isPending ? <RowsSkeleton rows={2} /> : null}
      {!isPending && (data ?? []).length === 0 ? <Empty>No invoices yet</Empty> : null}
      {(data ?? []).map((invoice) => (
        <Item
          key={invoice.id}
          mark={<Glyph icon={RiFileList3Line} />}
          title={
            <Link to="/d/settings/billing/invoices/$invoice" params={{ invoice: invoice.id }} className={rowLink}>
              {formatMonth(invoice.period_start)}
            </Link>
          }
          detail={`${invoice.number} · ${invoiceLabel(invoice)}`}
        >
          <span className="text-body-regular text-text-primary tabular-nums">
            {formatMoney(invoice.total_minor, invoice.currency)}
          </span>
        </Item>
      ))}
    </Section>
  );
}

function Details({ draft, canManage }: { draft: BillingDraft; canManage: boolean }) {
  const shown = draft.shown;
  if (!shown) {
    return null;
  }

  return (
    <Section title="Invoice details" description="Printed on every invoice. All optional.">
      <Row label="Billing email" description="Where invoices and receipts go. Empty sends them to you.">
        <Input
          aria-label="Billing email"
          type="email"
          size="small"
          className="w-64"
          value={shown.billing_email}
          placeholder="billing@company.com"
          maxLength={320}
          isDisabled={!canManage}
          onChange={(value) => draft.set("billing_email", value)}
        />
      </Row>
      <Row label="Company name">
        <Input
          aria-label="Company name"
          size="small"
          className="w-64"
          value={shown.legal_name}
          placeholder="Acme Ltd"
          maxLength={200}
          isDisabled={!canManage}
          onChange={(value) => draft.set("legal_name", value)}
        />
      </Row>
      <Row label="Address">
        <Textarea
          aria-label="Address"
          className="w-64"
          rows={3}
          value={shown.address}
          placeholder={"12 Admiralty Way\nLekki, Lagos"}
          maxLength={500}
          isDisabled={!canManage}
          onChange={(value) => draft.set("address", value)}
        />
      </Row>
      <Row label="Country">
        <ComboBox
          aria-label="Country"
          placeholder="Search countries"
          size="small"
          className="w-64"
          defaultItems={countries()}
          selectedKey={shown.country || null}
          isDisabled={!canManage}
          menuTrigger="focus"
          onSelectionChange={(key) => draft.set("country", key === null ? "" : String(key))}
        >
          {(country: Country) => (
            <ComboBoxItem id={country.code} textValue={country.name}>
              {country.name}
            </ComboBoxItem>
          )}
        </ComboBox>
      </Row>
      <Row label="Tax ID" description="Your TIN or VAT number.">
        <Input
          aria-label="Tax ID"
          size="small"
          className="w-64"
          value={shown.tax_id}
          maxLength={50}
          isDisabled={!canManage}
          onChange={(value) => draft.set("tax_id", value)}
        />
      </Row>
    </Section>
  );
}

export function BillingSettings() {
  const workspace = useAccount().workspace.id;
  const { data, error } = useQuery(billingQuery(workspace));
  const { data: caller } = useQuery(callerQuery(workspace));
  const canManage = (caller?.member?.permissions ?? []).includes("billing:write");
  const draft = useBillingDraft(workspace, data);
  const confirm = useConfirmCardCheck(workspace);
  useBlocker({
    shouldBlockFn: () => draft.dirty && !window.confirm("Leave without saving your changes?"),
    enableBeforeUnload: () => draft.dirty,
  });

  if (error) {
    const unavailable = error instanceof ApiError && error.code === "billing_unavailable";

    return (
      <SettingsPage title="Billing">
        <Section title="Billing">
          <Empty>{unavailable ? "Billing isn't set up on this server." : failureText(error)}</Empty>
        </Section>
      </SettingsPage>
    );
  }

  return (
    <SettingsPage
      title="Billing"
      description="Your monthly plan and anything past it, charged to your card."
      footer={
        <SaveBar
          dirty={draft.dirty}
          saving={draft.save.isPending}
          error={draft.save.error ? failureText(draft.save.error) : null}
          onSave={() => draft.save.mutate()}
          onDiscard={draft.discard}
        />
      }
    >
      {data ? (
        <>
          <Standing account={data} />
          <PaymentMethod
            account={data}
            canManage={canManage}
            confirming={confirm.isPending}
            onPaid={(reference) => confirm.mutate(reference)}
          />
          <Invoices />
          <Currency draft={draft} canManage={canManage} />
          <Details draft={draft} canManage={canManage} />
        </>
      ) : (
        <>
          <Section title="Payment method" loading rows={1} />
          <Section title="Invoice details" loading rows={4} />
        </>
      )}
    </SettingsPage>
  );
}
