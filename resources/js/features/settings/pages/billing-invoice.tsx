/*
 * One monthly invoice: its number, the month, how it stands, and every
 * line it was rated on. An invoice the card could not pay on its own,
 * such as one waiting on a one-time code, links to the page that
 * finishes it.
 */
import { RiArrowLeftLine, RiDownload2Line } from "@remixicon/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Badge } from "@/components/base/badges/badge";
import { Button } from "@/components/base/buttons/button";
import { toast } from "@/components/base/toast/toast";
import {
  type BillingInvoice,
  billingInvoiceQuery,
  billingInvoicesQuery,
  billingQuery,
  downloadInvoicePDF,
  formatMoney,
  formatMonth,
  invoiceLabel,
  payInvoice,
} from "@/lib/api/billing";

import { BillingLines } from "../billing-lines";
import { Empty, PageSkeleton, Row, Section, SettingsPage } from "../layout";
import { failureText } from "../teams";
import { useAccount } from "../use-account";

function statusDetail(invoice: BillingInvoice): string {
  switch (invoice.status) {
    case "paid":
      if (invoice.refunded_minor > 0) {
        return `${formatMoney(invoice.refunded_minor, invoice.currency)} returned to your card${invoice.refunded_at ? ` on ${day(invoice.refunded_at)}` : ""}.`;
      }
      return invoice.paid_at ? `Paid on ${day(invoice.paid_at)}` : "Paid";
    case "carried":
      return "Under the monthly minimum, so it rolls into next month's invoice instead of charging your card.";
    case "past_due":
      return invoice.next_attempt_at
        ? `Every card on file was declined. We try again on ${new Intl.DateTimeFormat(undefined, { dateStyle: "medium" }).format(new Date(invoice.next_attempt_at))}, or pay now.`
        : "Every card on file was declined. Add a card that works, then pay now.";
    case "open":
      return invoice.checkout_url ? "Your bank needs you to confirm this payment." : "Being charged to your card.";
    default:
      return "";
  }
}

function day(at: string): string {
  return new Intl.DateTimeFormat(undefined, { dateStyle: "medium" }).format(new Date(at));
}

/*
 * disputeDetail says where a dispute on the invoice's payment stands.
 */
function disputeDetail(status: BillingInvoice["dispute_status"]): string {
  switch (status) {
    case "open":
      return "This payment is being disputed with your bank. This page updates when it is settled.";
    case "won":
      return "The dispute was settled and the payment stands.";
    case "lost":
      return "The dispute was settled and the payment went back to your card.";
    default:
      return "";
  }
}

/*
 * save hands a downloaded file to the browser.
 */
function save(blob: Blob, name: string) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  link.click();
  URL.revokeObjectURL(url);
}

export function BillingInvoiceSettings({ invoice: id }: { invoice: string }) {
  const workspace = useAccount().workspace.id;
  const { data: invoice, error } = useQuery(billingInvoiceQuery(workspace, id));
  const client = useQueryClient();
  const pay = useMutation({
    mutationFn: () => payInvoice(workspace, id),
    onSuccess: (next) => {
      client.setQueryData(billingInvoiceQuery(workspace, id).queryKey, next);
      void client.invalidateQueries({ queryKey: billingInvoicesQuery(workspace).queryKey });
      void client.invalidateQueries({ queryKey: billingQuery(workspace).queryKey });
      if (next.status === "paid") {
        toast.success("Paid. Thank you.");
      } else if (next.checkout_url) {
        toast.success("Your bank wants you to confirm this payment.");
      } else {
        toast.error("Every card was declined. Add a card that works, then try again.");
      }
    },
    onError: (failure) => toast.error(failureText(failure)),
  });
  const download = useMutation({
    mutationFn: () => downloadInvoicePDF(workspace, id),
    onSuccess: (file) => save(file.blob, file.filename),
    onError: (failure) => toast.error(failureText(failure)),
  });

  if (error) {
    return (
      <SettingsPage title="Invoice">
        <Section title="Invoice">
          <Empty>{failureText(error)}</Empty>
        </Section>
      </SettingsPage>
    );
  }

  if (!invoice) {
    return <PageSkeleton />;
  }

  return (
    <SettingsPage
      title={`Invoice ${invoice.number}`}
      description={formatMonth(invoice.period_start)}
      actions={
        <>
          <Link to="/d/settings/$section" params={{ section: "billing" }}>
            <Button size="small" variant="secondary" leadingIcon={RiArrowLeftLine}>
              Billing
            </Button>
          </Link>
          <Button
            size="small"
            variant="secondary"
            leadingIcon={RiDownload2Line}
            loading={download.isPending}
            onClick={() => download.mutate()}
          >
            Download PDF
          </Button>
        </>
      }
    >
      <Section title="Status">
        <Row label={invoiceLabel(invoice)} description={statusDetail(invoice)}>
          {invoice.status === "open" && invoice.checkout_url ? (
            <a href={invoice.checkout_url} target="_blank" rel="noopener noreferrer">
              <Button size="small">Confirm payment</Button>
            </a>
          ) : invoice.status === "past_due" || invoice.status === "open" ? (
            <Button size="small" loading={pay.isPending} onClick={() => pay.mutate()}>
              Pay now
            </Button>
          ) : (
            <Badge>{invoice.currency}</Badge>
          )}
        </Row>
        {invoice.dispute_status !== "none" && (
          <Row
            label={invoice.dispute_status === "open" ? "Disputed" : "Dispute settled"}
            description={disputeDetail(invoice.dispute_status)}
          />
        )}
      </Section>
      <Section title="Lines">
        <BillingLines
          lines={invoice.lines ?? []}
          currency={invoice.currency}
          totalLabel="Total"
          totalMinor={invoice.total_minor}
        />
      </Section>
    </SettingsPage>
  );
}
