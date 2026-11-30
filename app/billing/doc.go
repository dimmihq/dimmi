/*
Package billing is dimmi Cloud's billing. A workspace is billed monthly
in arrears; a payment gateway keeps the card and charges it, and dimmi
meters, rates, invoices and chases. The gateway sits behind the Gateway
interface, so billing never names one, and every price comes from the
versioned price book the workspace is pinned to.

A workspace saves a card with a card check: a small charge on a hosted,
card-only checkout that proves the card works and leaves a token to
charge it again, refunded as soon as it is verified. Gateway webhooks
are kept in an inbox first and processed by a job, and nothing is
marked paid without asking the gateway again.
*/
package billing
