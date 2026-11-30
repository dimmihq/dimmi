/*
 * Opens a billing checkout over the page with the payment gateway's own
 * script, so the teammate never leaves the dashboard. Each gateway has
 * its opener here; a checkout from a gateway without one, or whose script
 * does not load, falls back to its hosted page, which sends the teammate
 * back with the reference.
 */
import type { BillingCheckout } from "./api/billing";

export interface CheckoutCallbacks {
  /* The payment went through; confirm it with its reference. */
  onPaid: (reference: string) => void;
  /* The teammate closed the checkout without paying. */
  onClosed: () => void;
}

interface PaystackPopup {
  resumeTransaction: (
    accessCode: string,
    callbacks: {
      onSuccess: (transaction: { reference: string }) => void;
      onCancel: () => void;
      onError?: (error: { message?: string }) => void;
    },
  ) => void;
}

declare global {
  interface Window {
    PaystackPop?: new () => PaystackPopup;
  }
}

const paystackScript = "https://js.paystack.co/v2/inline.js";

let paystackLoading: Promise<void> | null = null;

/*
 * loadPaystack loads Paystack's inline script once.
 */
function loadPaystack(): Promise<void> {
  if (window.PaystackPop) {
    return Promise.resolve();
  }
  paystackLoading ??= new Promise<void>((resolve, reject) => {
    const script = document.createElement("script");
    script.src = paystackScript;
    script.async = true;
    script.onload = () => resolve();
    script.onerror = () => {
      paystackLoading = null;
      script.remove();
      reject(new Error("Paystack's checkout did not load."));
    };
    document.head.appendChild(script);
  });

  return paystackLoading;
}

async function openPaystack(checkout: BillingCheckout, callbacks: CheckoutCallbacks): Promise<void> {
  await loadPaystack();
  const Popup = window.PaystackPop;
  if (!Popup) {
    throw new Error("Paystack's checkout did not load.");
  }
  new Popup().resumeTransaction(checkout.client_token, {
    onSuccess: (transaction) => callbacks.onPaid(transaction.reference),
    onCancel: callbacks.onClosed,
  });
}

/*
 * openCheckout opens the checkout over the page, or sends the teammate to
 * its hosted page when the gateway's script cannot open it.
 */
export async function openCheckout(checkout: BillingCheckout, callbacks: CheckoutCallbacks): Promise<void> {
  if (checkout.gateway === "paystack" && checkout.client_token) {
    try {
      await openPaystack(checkout, callbacks);

      return;
    } catch {
      // Fall through to the hosted page.
    }
  }
  window.location.assign(checkout.url);
}
