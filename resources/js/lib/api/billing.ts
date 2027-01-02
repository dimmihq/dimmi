/*
 * A workspace's billing on dimmi Cloud: the currency and price book it
 * is billed on, the details its invoices print, and its saved cards. A
 * card is saved with a card check: a small charge on the payment
 * gateway's hosted checkout, refunded once the card is verified. The
 * checkout sends the teammate back with a reference, which confirms it.
 */
import { queryOptions } from "@tanstack/react-query";

import { request, requestFile } from "./client";

export type BillingCurrency = "USD" | "NGN";

export interface BillingCard {
  object: "billing_card";
  id: string;
  brand: string;
  last4: string;
  exp_month: string;
  exp_year: string;
  bank: string;
  currency: BillingCurrency;
  is_default: boolean;
  created_at: string;
}

export interface BillingAccount {
  object: "billing_account";
  currency: BillingCurrency;
  price_book: string;
  gateway: string;
  status: "free" | "card_on_file" | "past_due" | "suspended";
  billing_email: string | null;
  legal_name: string;
  address: string;
  country: string;
  tax_id: string;
  card_required_at: string | null;
  ai_paused_at: string | null;
  cards: BillingCard[];
}

export interface BillingChange {
  currency?: BillingCurrency;
  billing_email?: string;
  legal_name?: string;
  address?: string;
  country?: string;
  tax_id?: string;
}

export const billingKey = (workspace: string) => ["workspace", workspace, "billing"] as const;

export function billingQuery(workspace: string) {
  return queryOptions({
    queryKey: billingKey(workspace),
    queryFn: () => request<BillingAccount>("GET", "/billing", undefined, { workspace }),
    retry: false,
  });
}

export function updateBilling(workspace: string, change: BillingChange): Promise<BillingAccount> {
  return request<BillingAccount>("PATCH", "/billing", change, { workspace });
}

export interface BillingCheckout {
  object: "billing_checkout";
  gateway: string;
  url: string;
  client_token: string;
}

/*
 * startCardCheck opens a card checkout: its hosted page, and the token the
 * gateway's own script opens it with over the page.
 */
export function startCardCheck(workspace: string): Promise<BillingCheckout> {
  return request<BillingCheckout>("POST", "/billing/card-checks", {}, { workspace });
}

/*
 * confirmCardCheck finishes the card check the teammate came back from.
 */
export function confirmCardCheck(workspace: string, reference: string): Promise<BillingAccount> {
  return request<BillingAccount>("POST", "/billing/card-check-confirmations", { reference }, { workspace });
}

/*
 * makeCardDefault makes a saved card the one invoices are charged to first.
 */
export function makeCardDefault(workspace: string, card: string): Promise<BillingAccount> {
  return request<BillingAccount>("PATCH", `/billing/cards/${card}`, { is_default: true }, { workspace });
}

/*
 * removeCard removes a saved card; the workspace keeps at least one.
 */
export function removeCard(workspace: string, card: string): Promise<BillingAccount> {
  return request<BillingAccount>("DELETE", `/billing/cards/${card}`, undefined, { workspace });
}

export interface BillingLine {
  kind:
    | "plan"
    | "conversations_ai"
    | "conversations_human"
    | "free_conversations"
    | "included_conversations"
    | "credits"
    | "free_credits"
    | "videos"
    | "included_videos"
    | "email"
    | "voice_calls"
    | "carried";
  description: string;
  quantity: number;
  rate: string;
  amount_minor: number;
}

export interface BillingUsage {
  object: "billing_usage";
  period_start: string;
  period_end: string;
  currency: BillingCurrency;
  price_book: string;
  counts: {
    ai_conversations: number;
    ai_on_own_key: number;
    human_conversations: number;
    extra_ai_units: number;
    credit_runs: number;
    emails: number;
    videos: number;
  };
  included_videos: number;
  free_conversations: number;
  free_conversations_once: boolean;
  free_conversations_used: number;
  lines: BillingLine[];
  total_minor: number;
  free_ends_at: string;
  free_ended: boolean;
  included_conversations: number;
  included_conversations_used: number;
  plan_amount_minor: number;
  plan_started_at: string | null;
  plan_billed_until: string | null;
}

export type BillingInvoiceStatus = "open" | "paid" | "carried" | "past_due" | "void";

export const invoiceStatus: Record<BillingInvoiceStatus, string> = {
  open: "Due",
  paid: "Paid",
  carried: "Carried to next month",
  past_due: "Past due",
  void: "Void",
};

/*
 * invoiceLabel names where an invoice stands, counting refunds on a paid
 * one.
 */
export function invoiceLabel(invoice: Pick<BillingInvoice, "status" | "total_minor" | "refunded_minor">): string {
  if (invoice.status === "paid" && invoice.refunded_minor > 0) {
    return invoice.refunded_minor >= invoice.total_minor ? "Refunded" : "Partly refunded";
  }

  return invoiceStatus[invoice.status];
}

export interface BillingInvoice {
  object: "billing_invoice";
  id: string;
  number: string;
  period_start: string;
  period_end: string;
  currency: BillingCurrency;
  status: BillingInvoiceStatus;
  total_minor: number;
  checkout_url: string | null;
  next_attempt_at: string | null;
  paid_at: string | null;
  refunded_minor: number;
  refunded_at: string | null;
  dispute_status: "none" | "open" | "won" | "lost";
  created_at: string;
  lines?: BillingLine[];
}

export function billingUsageQuery(workspace: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "billing", "usage"] as const,
    queryFn: () => request<BillingUsage>("GET", "/billing/usage", undefined, { workspace }),
    retry: false,
  });
}

export function billingInvoicesQuery(workspace: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "billing", "invoices"] as const,
    queryFn: () => request<BillingInvoice[]>("GET", "/billing/invoices", undefined, { workspace }),
    retry: false,
  });
}

/*
 * payInvoice charges an unpaid invoice to the workspace's cards now.
 */
export function payInvoice(workspace: string, invoice: string): Promise<BillingInvoice> {
  return request<BillingInvoice>("POST", `/billing/invoices/${invoice}/payments`, {}, { workspace });
}

/*
 * downloadInvoicePDF fetches an invoice as a PDF file.
 */
export function downloadInvoicePDF(workspace: string, invoice: string) {
  return requestFile(`/billing/invoices/${invoice}/pdf`, "application/pdf", { workspace });
}

export function billingInvoiceQuery(workspace: string, invoice: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "billing", "invoices", invoice] as const,
    queryFn: () => request<BillingInvoice>("GET", `/billing/invoices/${invoice}`, undefined, { workspace }),
    retry: false,
  });
}

/*
 * formatMoney writes an amount in a currency's minor unit for a reader,
 * such as $36.60 or ₦18,000.
 */
export function formatMoney(minor: number, currency: BillingCurrency): string {
  return new Intl.NumberFormat(undefined, {
    style: "currency",
    currency,
    currencyDisplay: "narrowSymbol",
    minimumFractionDigits: minor % 100 === 0 ? 0 : 2,
  }).format(minor / 100);
}

/*
 * formatMonth names the calendar month a period starts in, such as
 * October 2026.
 */
export function formatMonth(periodStart: string): string {
  return new Intl.DateTimeFormat(undefined, { month: "long", year: "numeric", timeZone: "UTC" }).format(
    new Date(periodStart),
  );
}
