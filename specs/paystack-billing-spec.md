# Paystack billing spec

Status: decided, 2026-11-29. Steps 1 to 3 are built; see Build order. Owner decisions are listed at the end.

## Where we are

- The pricing page, terms clause 12 and privacy policy already promise usage billing through Paystack, monthly in arrears, in USD. No billing code exists.
- Seams exist:
  - `contracts.BillingStatus` (`HasPaid`) drives the messenger badge.
  - `contracts.Entitlements` drives every cap.
  - `app.App` takes both as optional drivers, and the defaults fill only nil fields (`app/providers/widget_actions.go:81-105`).
- The cloud build tag exists (`config/edition_cloud.go`), but no cloud-only package exists yet.
- Billing permissions exist and nothing checks them: `billing:read`, `billing:write`, `billing:cap_unrestricted` (`app/auth/roles.go:79,95`).
- Suspension exists (`workspaces.suspended_at`, `SuspendWorkspace`), CLI only. Its header already names "an unpaid bill" as a reason.
- The AI spend cap is measured against provider cost. `app/ai/pipeline/spend.go:11-16` says to switch it to dimmi charges once billing exists.
- Metering is partial:
  - Present: `conversation_facts` (`ai_involved`, `ai_answers`), `conversations.ai_reply_count`, `operator_threads`, `email_sending_stats`, `broadcast_recipients`, `ai_run_steps.provider_key_id`.
  - Missing: a counter that applies the published counting rules.

## What Paystack can and can't do

- **USD:** only Nigeria and Kenya merchants can charge and settle in USD.
  - Nigeria needs a Zenith USD domiciliary account. Kenya needs a USD account at a Kenyan bank.
  - Ghana and South Africa can only charge in local currency.
- **Plans and Subscriptions:** fixed amount per cycle. There is no metering, no tiers and no proration, and a failed renewal is not retried. They are useless for our price book.
- **Charge Authorization** (`POST /transaction/charge_authorization`) charges any amount against a saved card. This is the path to use.
  - Reusable instruments are cards in every market, plus direct debit in Nigeria only.
  - Mobile money and M-Pesa are not reusable.
- **Getting an authorization:** a first checkout with `channels: ["card"]`. The minimum is $2 in USD. Keep `authorization_code` only when `reusable` is true.
- **Email binding:** an authorization can only be charged with the email that created it, so store that email next to the code.
- **Idempotency:** there is no idempotency header; references are unique per integration. Use a deterministic reference per charge attempt.
- **2FA challenges:** some charges come back `paused: true` with an `authorization_url`, and the customer has to finish them.
- **Webhooks:**
  - Use the new `Paystack-Signature: t=…,v1=…`: HMAC-SHA512 over `t.rawBody` with a `whsec_` secret, reject anything with `t` more than 300s off, compare in constant time.
  - The legacy `x-paystack-signature` still exists.
  - Retries continue for 72h. Resends are not idempotent.
- **What we build ourselves:** there is no tax engine, no invoices beyond Payment Requests, no customer portal, no credit notes and no smart retries. We own the scheduler, invoices, dunning and receipts.
- **SDK:** there is no official Go SDK. Write a thin client; the OpenAPI spec is at `PaystackOSS/openapi`.
- **Limits:** 600 requests/min live, and 1,200/min for charge_authorization.
- **Disputes:** must be answered within 16 hours, or Paystack accepts them and refunds from our balance.

Conclusion: Paystack is our card vault and charger. dimmi owns metering, rating, invoicing, dunning and entitlements.

## Architecture

```
usage sources ─▶ billable_events (ledger, idempotent)
                     │ nightly + live counters
                     ▼
              usage_periods (per workspace per month)
                     │ 1st of month, UTC
                     ▼
              invoices + invoice_lines ──▶ charge_authorization ──▶ Paystack
                     ▲                                              │
                     └──────── paystack_events (webhook inbox) ◀────┘
```

- **Package:** `app/billing/` holds the rater, invoicer, dunning and the Paystack client. Its wiring file is `//go:build cloud`, so self-host never compiles billing in.
- **Drivers it sets on `app.App`:**
  - `BillingStatus`: `HasPaid` is true when an invoice has been paid.
  - `Entitlements`: the card gate and an unpaid state, read through the existing contract.
- **Config:** a `billing.paystack` section with `public_key`, `secret_key` and `webhook_secret`, each `secret:"true"`. `settle(edition)` requires them on cloud production, enforced in `cloud_guards.go`.

## Pricing plan (owner, 2026-11-29)

A month's invoice has two usage parts, plus email.

1. **Conversations**
   - The price bands stay as they are, and the first 100 are free.
   - They count customer conversations only. Operator threads no longer count, and no longer use the free 100.
   - An AI conversation on the workspace's own key is charged at the human rate.
2. **AI credits**
   - Operator threads, Operator routine runs, simulations and their judging spend credits.
   - A run costs `cost_micros` at list rates from `resources/ai/prices.json` × `CREDIT_MARKUP` (2).
   - The first $2 of credits each month is free.
   - A run on the workspace's own key costs nothing; the provider bills the tokens.
3. **Email:** $0.50 per 1,000 broadcast and series sends. Unchanged.

Rules around it:

- **Card:** required at conversation 101, at the first broadcast, or when the free credits run out, whichever comes first.
- **Spend cap:** the monthly cap covers credits. At the cap, Operator and simulations pause, and customer conversations keep running.
- **Calculator:** the site's calculator prices a typical Operator thread at 5¢ and a simulation at 3¢, both estimates. Replace them with medians from staging once there is real usage.
- **Metering:** credits come from the existing run ledger. Each Operator, routine and simulation run writes a `billable_events` row of kind `ai_credits` with its cost micros. This is simpler than conversation counting.

## Gateways and price books (owner, 2026-11-29)

- **Gateway behind an interface.** `app/billing` talks to a `Gateway` interface; Paystack is one driver in its own package. Tables say `gateway`, `gateway_customer_id`, `token_encrypted` and `fingerprint`, never Paystack names. Webhooks go through a per-gateway adapter into one `billing_gateway_events` inbox. `billing.gateway` picks the driver.
- **Prices live in one place.** Every price, allowance and threshold, in every currency, is in `resources/billing/price-books/<id>.json`. The site and the Go rater both read it.
- **Price books are versioned.** Each book has an id (`2026-12`) and a `model` (`usage` today; a subscription model can be added later). `billing.price_book` names the book new workspaces get, and `billing_accounts.price_book` pins each workspace to its own. Changing prices means adding a book: existing workspaces stay where they are until they are moved on purpose.

## Naira billing (owner, 2026-11-29)

Workspaces pick USD or NGN. The currency is a billing setting that applies from the next month, never mid-month. It defaults to NGN for a Nigerian card and USD otherwise. USD charging waits for Paystack to enable USD on the integration; NGN works now.

Naira has its own price book, set for the local market rather than converted. It starts at ₦100 per AI conversation, so 300 conversations come to about ₦30,000 (about $20).

| Conversations a month | AI | Human, or AI on own key |
|---|---|---|
| First 100 | free | free |
| 101–500 | ₦100 | ₦50 |
| 501–1,000 | ₦80 | ₦40 |
| 1,001–2,500 | ₦55 | ₦15 |
| 2,501–5,000 | ₦35 | ₦10 |
| 5,001–10,000 | ₦35 | ₦7 |

- **Free AI credits:** ₦3,000 a month. Credits are model cost × 2, converted at the month's rate.
- **Email:** ₦750 per 1,000 sends.
- **Carry-over threshold:** months under ₦15,000 roll into the next one.
- **Card check:** ₦100, refunded straight away.
- **Pricing page:** a USD / NGN toggle above the calculator. The competitor comparison stays in USD.

Money is stored in minor units of the invoice's currency (kobo or cents) on invoices, with the currency on every money row.

## Data model

| Table | Purpose |
|---|---|
| `billing_accounts` | One per workspace. Billing email, Paystack `customer_code`, status (`free`, `card_on_file`, `past_due`, `suspended`), `card_required_at`. |
| `payment_methods` | `authorization_code` encrypted at rest, `signature` (dedupe), brand, last4, expiry, `country_code`, `email`, `reusable`, `is_default`, `deactivated_at`. |
| `billable_events` | Ledger. `(workspace_id, period, kind, source_id, unit_key)` unique. Kinds: `conversation_ai`, `conversation_human`, `ai_reply_block` (each 10 AI replies), `operator_thread`, `email_bulk`. Records whether the event was priced on a managed or own model. |
| `usage_periods` | Monthly rollup per workspace: counts per kind, running estimate in micros, `rated_at`. |
| `invoices` | Number (own sequence), period, subtotal, waived, total, currency USD, status (`draft`, `open`, `paid`, `waived`, `past_due`, `uncollectible`, `refunded`), `due_at`, `paid_at`, PDF path. |
| `invoice_lines` | Band lines (for example "AI conversations 101–500 @ $0.10"), email lines, credits. |
| `charges` | Each attempt: invoice, payment method, reference `inv_<id>_<attempt>`, status, `paused_url`, gateway response, fees. |
| `billing_credits` | The card-check charge credited to the first invoice, plus goodwill credits. |
| `refunds`, `disputes` | Mirrors of Paystack state for the admin view and the audit log. |
| `paystack_events` | Webhook inbox: raw body, event, `dedupe_key` (event plus data id), status. Same pattern as `channel_inbound_events`. |

Money is stored as int64 USD micros, the same as AI spend. Round to cents only on invoice lines.

## Metering: the counting rules

Implement the rules published on `site/src/pages/pricing.tsx:50-56` and in terms clause 12 exactly:

1. A conversation is charged once until it has been quiet for 7 days. After that, a new customer message opens a new billable unit.
2. It counts as AI if the agent replied at least once, otherwise human.
3. Every 10 AI replies in one conversation add one more AI unit.
4. Outbound conversations are free until the customer replies.
5. Every Operator thread is one AI unit.
6. When the AI replies used the workspace's own key or ChatGPT plan, the unit is priced at the human rate. The source is the step's `provider_key_id` not pointing at the managed `dimmi` key. This needs a per-conversation `ai_model_source` mark written at run time.
7. Broadcast and series email costs $0.50 per 1,000 sends (`broadcast_recipients.sent_at`, series sends). Ordinary 1:1 replies are free.
8. Spam, test-mode, deleted, merged and imported conversations are never billed. `billing.test_mode_cap` is already in the catalog.

- **When events are written:** at the moment each rule fires, through `PushTx` in the same transaction as the message or run. A nightly reconcile job then recomputes from `conversation_facts` and fixes any drift.
- **Rating** reuses the graduated band logic from `site/src/pricing/prices.ts`, ported to Go. One shared JSON price book is better: the site imports it, Go embeds it, and a test checks that both produce the same bill.

## Flows

### Card gate (at conversation 101 or the first broadcast)

- When the live counter crosses 100, or a broadcast is about to send, check for a card. Without a card, set `card_required_at`, email the owners, and lock the dashboard so it shows only the add-card screen.
- Everything customer-facing keeps running. See decision 5.
- **Adding a card:**
  1. `POST /transaction/initialize` with `amount: 200` (USD cents), `currency: USD`, `channels: ["card"]`, and metadata containing the workspace id.
  2. Show Popup/InlineJS in the dashboard.
  3. Verify the transaction, store the authorization, and refund the $2.

### Monthly invoice (1st of the month, 02:00 UTC, scheduled in `routes/console.go`)

1. Close last month's `usage_periods`, then rate them. Draft the invoice.
2. Add any carried balance. If the total is still under $10, mark it `carried` and roll it into next month. No charge, no email.
3. Otherwise finalize it, render the PDF and email it, then queue a `ChargeInvoice` job.
4. `ChargeInvoice` calls `charge_authorization` with a deterministic reference. Then:
   - Success, or `charge.success` arrives: mark it `paid` and send the receipt.
   - `paused`: email the customer the `authorization_url`.
   - Failed: go to dunning.

### Several cards (owner, 2026-11-29)

- A workspace may save several cards. The default card is charged first.
- `ChargeInvoice` tries the default card, then every other saved card in turn, newest first, until one passes.
- The card that passes becomes the default, so the next invoice starts with the card that works.
- Only when every card fails does the invoice go to dunning.
- The workspace keeps at least one card once it has one; removing the default makes the newest other card the default.

### Dunning

- Retry on days 1, 3, 7 and 15 after the failure, each time against the default card and then the others.
- Email each failure with a link to update the card.
- Day 15: past due for 15 days satisfies terms clause 12's notice, then `SuspendWorkspace` with reason `unpaid`. Paying unsuspends immediately.
- `subscription.expiring_cards` doesn't apply because we don't use subscriptions. Run our own monthly job over `payment_methods.expiry` instead.

### Webhooks

- Route: `POST /webhooks/paystack` in `routes/webhooks.go`. No session; verify `Paystack-Signature`, store in `paystack_events`, then `PushTx` the process job. Return 200 fast.
- Events handled:
  - `charge.success`: reconcile the charge and invoice, and catch card-check payments.
  - `refund.*`: update the refund and the invoice.
  - `charge.dispute.create`/`remind`/`resolve`: alert the owner on Slack or email immediately, because of the 16h window.
- Always re-verify with `GET /transaction/verify/:reference` before marking anything paid.

### Spend cap

- Switch `spend.go` to measure dimmi charges for the month (`usage_periods` estimate) instead of provider cost.
- Rename nothing in the API. The field stays a monthly cap in USD, and its meaning matches what the docs already say.

## Surfaces

- **Settings → Billing** (Administration group, needs `billing:read`/`billing:write`):
  - Card on file, with replace.
  - Billing email.
  - This month's usage and estimate, broken down by band.
  - Invoice list with PDFs.
  - The navigation test that asserts no Billing page (`navigation.test.ts:25-31`) is flipped.
- **Card gate:** in-app prompt plus email. The UX is confirmed with the owner before it is built.
- **API:** dashboard routes are `.Internal()` for now, so there is no public contract or SDK change yet. A later public `GET /api/v1/billing/usage` is additive.
- **Audit log:**
  - `billing.card_added`, `billing.card_removed`, `billing.invoice_paid`, `billing.payment_failed`.
  - `billing.plan_changed` is already referenced in a test.
- **Admin CLI:** `billing:invoice <slug> <period>`, `billing:credit`, `billing:refund`, `billing:waive`. These are for support.
- **Docs:**
  - A billing page in `docs/` covering how counting works and what happens when a payment fails.
  - Update `cloud-vs-self-hosted.mdx`.
- **Legal:** fix the items in `specs/legal-pages-review.md` about Paystack and USD once the entity is confirmed.

## Enterprise (over 10k a month)

- Order Form customers get Paystack Payment Requests: `line_items`, `tax`, `due_date`, Net 30, hosted pay page. Wire transfer is the alternative.
- The same invoices table is used, with `collection_method = invoice`.

## Testing

- A fake Paystack driver behind an interface, for feature tests: charge success, paused, declined, and webhook replay or duplicate.
- Test keys plus the Paystack test cards for one manual end-to-end run on staging:
  - 4084 0840 8408 4081: reusable success.
  - 4084 0800 0067 0037: insufficient funds.
  - 4084 0800 0067 1803: refund fails.
- A rater golden test that checks the Go bill equals the site's `bill()` across a grid of usage.
- Metering tests for each counting rule.

## Build order

1. **Built.** Gateway interface and Paystack driver, config, webhook inbox, `billing_accounts`/`payment_methods`, the card check in the Paystack popup, several cards.
2. **Built, differently.** Metering reads the month straight from `messages`, `ai_runs`/`ai_run_steps` and `broadcast_recipients` (`database/queries/billing_usage.sql`) instead of a ledger written at each event. There is nothing to drift, so no nightly reconcile is needed. The price book is shared with the site.
3. **Built.** The rater (`app/billing/rate.go`), invoices and lines, carry-over, the monthly close (1st, 02:00 UTC, and `dimmi billing:close-month`), `ChargeInvoice` with card fallback, the `HasPaid` driver, and the Usage page and invoice pages. Invoice PDFs (`app/drivers/pdf`, behind `billing.DocumentRenderer`) and the receipt, confirm-payment and payment-failed emails are built too.
4. **Dunning built.** A declined invoice is tried again 1, 3, 7 and 15 days after the first decline, then the workspace is suspended with reason `unpaid`. Billing stays writable while suspended; a working card or Pay now settles it and lifts the suspension. Refunds and disputes are handled in the Paystack dashboard; `refund.*` and `charge.dispute.*` webhooks record the refunded amount and the dispute status on the invoice (`app/billing/refunds.go`). A lost dispute's money comes back as a refund event, and the invoice is not charged again.
5. Card gate built; the spend cap switched to charges is next. (Settings → Billing and Usage are built.)
6. Docs, legal fixes, and the enterprise Payment Request path.

## Decisions (owner, 2026-11-29)

1. **Merchant entity: Nigeria.**
   - Charges and settlement are in USD, into a Zenith USD domiciliary account.
   - Fees are 3.9% on international USD cards and 4.5% on Amex.
2. **International cards: on.** Request them in Paystack dashboard Preferences after compliance.
3. **Card check: refund.**
   - After the $2 check is verified, call `POST /refund` straight away. Nothing goes to `billing_credits`.
4. **Months under $10: carried over.**
   - An invoice under $10 is drafted with status `carried`, and its total moves onto the next month's invoice as a "Carried from <month>" line.
   - A card is charged only once the running total reaches $10.
   - Open question: what happens to a carried balance when a workspace closes. Proposal: charge it if it is at least $2, the Paystack minimum, and waive anything smaller.
   - Terms clause 12 ("isn't charged") and the pricing FAQ change to "rolls into the next month".
5. **Card gate: the dashboard locks, the product keeps running.**
   - From conversation 101, or the first broadcast, without a card, members see only the add-card screen.
   - The messenger, AI agent, workflows, automations, channels and webhooks keep working, and usage keeps being metered.
   - There is no grace timer. Adding a card unlocks the dashboard immediately.
   - The gate is enforced server-side for dashboard sessions: a 402 `card_required` on app routes, except billing, auth and the account itself.
   - The API keys and messenger API are not gated.
   - A broadcast already sending finishes; sending a new one without a card is refused and closes the dashboard.
   - A sweep every five minutes closes the dashboard of a cardless workspace whose month comes to more than nothing.
   - Owners and admins only (never the billing email) are emailed at 50, 80 and 100 percent of the free conversations, once each a month, and when the dashboard closes.
   - From 50 percent, the sidebar shows owners and admins a meter of the free conversations with a link to add a card.
   - The locked screen explains why: the free conversations used, what keeps running, the refunded card check and monthly billing. Members without billing access are told to ask an owner or admin.
6. **No VAT. Tax IDs on invoices.**
   - Invoices carry no VAT line and no tax engine is built.
   - Terms clause 12 already says prices exclude VAT, so the terms need no change.
   - We revisit this only if dimmi passes the Nigerian small-company threshold or the accountant says otherwise.
   - `billing_accounts` gains legal name, address, country and the customer's tax ID. All are optional and printed on invoices.
   - dimmi's TIN is set in config and printed on every invoice.
7. **Scope: per workspace.** One `billing_accounts` row per workspace.
8. **Dunning:**
   - Retry on days 1, 3, 7 and 15.
   - Suspend at day 15 with reason `unpaid`.
   - Paying unsuspends immediately.
