/*
 * A workspace's billing on dimmi Cloud: the currency and price book it
 * is billed on, the details its invoices print, and its saved cards. A
 * card is saved with a card check: a small charge on the payment
 * gateway's hosted checkout, refunded once the card is verified. The
 * checkout sends the teammate back with a reference, which confirms it.
 */
import { queryOptions } from "@tanstack/react-query";

import { request } from "./client";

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
