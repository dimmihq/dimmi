/*
 * The line under the cards that says who secures the payments: the
 * gateway's mark and name, and for Paystack that it is a Stripe company.
 * Marks are the brands' own, kept at their own colors.
 */

function PaystackMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 25 28" aria-hidden className={className}>
      <path
        fill="#00C3F7"
        d="M22.32 2.663H1.306C.594 2.663 0 3.263 0 3.985v2.37c0 .74.594 1.324 1.307 1.324h21.012c.73 0 1.307-.602 1.324-1.323V4.002c0-.738-.594-1.34-1.323-1.34zm0 13.192H1.306a1.3 1.3 0 00-.924.388 1.33 1.33 0 00-.383.935v2.37c0 .74.594 1.323 1.307 1.323h21.012c.73 0 1.307-.584 1.324-1.322v-2.371c0-.739-.594-1.323-1.323-1.323zm-9.183 6.58H1.307c-.347 0-.68.139-.924.387a1.33 1.33 0 00-.383.935v2.37c0 .74.594 1.323 1.307 1.323H13.12c.73 0 1.307-.6 1.307-1.322v-2.371a1.29 1.29 0 00-1.29-1.323zM23.643 9.258H1.307c-.347 0-.68.14-.924.387a1.33 1.33 0 00-.383.936v2.37c0 .739.594 1.323 1.307 1.323h22.32c.73 0 1.306-.601 1.306-1.323v-2.37a1.301 1.301 0 00-1.29-1.323z"
      />
    </svg>
  );
}

function StripeMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" aria-hidden className={className}>
      <path
        fill="#635BFF"
        d="M13.976 9.15c-2.172-.806-3.356-1.426-3.356-2.409 0-.831.683-1.305 1.901-1.305 2.227 0 4.515.858 6.09 1.631l.89-5.494C18.252.975 15.697 0 12.165 0 9.667 0 7.589.654 6.104 1.872 4.56 3.147 3.757 4.992 3.757 7.218c0 4.039 2.467 5.76 6.476 7.219 2.585.92 3.445 1.574 3.445 2.583 0 .98-.84 1.545-2.354 1.545-1.875 0-4.965-.921-6.99-2.109l-.9 5.555C5.175 22.99 8.385 24 11.714 24c2.641 0 4.843-.624 6.328-1.813 1.664-1.305 2.525-3.236 2.525-5.732 0-4.128-2.524-5.851-6.594-7.305h.003z"
      />
    </svg>
  );
}

/*
 * PoweredBy names the gateway that keeps the cards. Only Paystack has a
 * line today; another gateway shows nothing until it gets one.
 */
export function PoweredBy({ gateway }: { gateway: string }) {
  if (gateway !== "paystack") {
    return null;
  }

  return (
    <p className="flex flex-wrap items-center gap-x-1.5 gap-y-1 py-3 pe-3 text-body-2-regular text-text-tertiary">
      <span>Payments secured by</span>
      <span className="inline-flex items-center gap-1 text-text-secondary">
        <PaystackMark className="size-3.5" />
        Paystack,
      </span>
      <span>a</span>
      <span className="inline-flex items-center gap-1 text-text-secondary">
        <StripeMark className="size-3.5" />
        Stripe
      </span>
      <span>company.</span>
    </p>
  );
}
