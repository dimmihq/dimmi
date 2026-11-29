import { createFileRoute } from "@tanstack/react-router";

import { BillingInvoiceSettings } from "@/features/settings/pages/billing-invoice";

export const Route = createFileRoute("/d/settings/billing/invoices/$invoice")({
  component: BillingInvoiceRoute,
});

function BillingInvoiceRoute() {
  const { invoice } = Route.useParams();

  return <BillingInvoiceSettings key={invoice} invoice={invoice} />;
}
