import type { Ticket } from "@/lib/api/tickets";
import { Icon, type IconName } from "./icon";

const icons: Record<string, IconName> = {
  question: "question-line",
  bug: "bug-line",
  refund: "refund-2-line",
  list: "file-list-3-line",
  briefcase: "briefcase-4-line",
  support: "customer-service-2-line",
  route: "route-line",
  "alarm-warning": "alarm-warning-line",
  stack: "stack-line",
  flash: "flashlight-line",
};

const kinds: Record<Ticket["type"]["kind"], IconName> = {
  customer: "coupon-3-line",
  back_office: "briefcase-4-line",
  tracker: "route-line",
};

export function TicketIcon({ type, size = 20 }: { type: Pick<Ticket["type"], "icon" | "kind">; size?: number }) {
  return <Icon name={icons[type.icon.replace(/^ri-|-line$/g, "")] ?? kinds[type.kind]} size={size} color="text2" />;
}
