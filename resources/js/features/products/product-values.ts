/*
 * What a product's form holds, what it must have before it is saved,
 * the request it makes, and how a product's last sign-in reads.
 */
import { ApiError } from "@/lib/api/client";
import type { ProductConnection, ProductConnectionInput } from "@/lib/api/products";

export type ProductValues = {
  name: string;
  address: string;
  signIn: string;
  username: string;
  password: string;
  authenticator: string;
  instructions: string;
  hosts: string;
  allowChanges: boolean;
};

export type ProductProblems = Partial<Record<keyof ProductValues | "form", string>>;

export function productValues(connection?: ProductConnection): ProductValues {
  return {
    name: connection?.name ?? "",
    address: connection?.address ?? "",
    signIn: connection?.sign_in_address ?? "",
    username: connection?.username ?? "",
    password: "",
    authenticator: "",
    instructions: connection?.instructions ?? "",
    hosts: (connection?.hosts ?? []).join(", "),
    allowChanges: connection?.allow_changes ?? false,
  };
}

/*
 * hasMore says whether a product uses any of the fields kept under More
 * settings, so they open with it.
 */
export function hasMore(values: ProductValues): boolean {
  return values.signIn !== "" || values.instructions !== "" || values.hosts !== "";
}

const address = /^https?:\/\/[^\s/]+/;

export function checkProduct(values: ProductValues, stored: boolean): ProductProblems {
  const problems: ProductProblems = {};
  if (!values.name.trim()) {
    problems.name = "Give the product a name.";
  }
  if (!address.test(values.address.trim())) {
    problems.address = "Enter the full address, starting with https://.";
  }
  if (values.signIn.trim() && !address.test(values.signIn.trim())) {
    problems.signIn = "Enter the full address, starting with https://.";
  }
  if (values.username.trim() && !values.password && !stored) {
    problems.password = "Enter the test account's password.";
  }

  return problems;
}

/*
 * productBody is what saving sends. The password and authenticator key
 * are left out when empty, since an empty one would clear what is stored.
 */
export function productBody(values: ProductValues): ProductConnectionInput {
  const body: ProductConnectionInput = {
    name: values.name.trim(),
    address: values.address.trim(),
    sign_in_address: values.signIn.trim(),
    username: values.username.trim(),
    instructions: values.instructions.trim(),
    hosts: values.hosts.split(/[\s,]+/).filter(Boolean),
    allow_changes: values.allowChanges,
  };
  if (values.password) {
    body.password = values.password;
  }
  if (values.authenticator.trim()) {
    body.authenticator_key = values.authenticator.trim();
  }

  return body;
}

const fields: Record<string, keyof ProductValues> = {
  name: "name",
  address: "address",
  sign_in_address: "signIn",
  username: "username",
  password: "password",
  authenticator_key: "authenticator",
  instructions: "instructions",
  hosts: "hosts",
};

/*
 * productRefusal places the server's refusal beside the field it is
 * about, or above the buttons when it is about none.
 */
export function productRefusal(error: unknown): ProductProblems {
  if (!(error instanceof ApiError)) {
    return { form: "dimmi could not reach the server. Check your connection and try again." };
  }
  const problems: ProductProblems = {};
  for (const [field, message] of Object.entries(error.fields)) {
    const key = fields[field.split(/[.[]/)[0] ?? field];
    if (key) {
      problems[key] = message;
    }
  }

  return Object.keys(problems).length > 0 ? problems : { form: error.message };
}

/*
 * productLook is the chip of a product: how its last sign-in went, or
 * that it has not been tried.
 */
export function productLook(connection: Pick<ProductConnection, "last_error" | "signed_in_at" | "username">): {
  label: string;
  tone: "lime" | "rose" | "neutral";
} {
  if (connection.last_error) {
    return { label: "Can't sign in", tone: "rose" };
  }
  if (connection.signed_in_at) {
    return { label: "Signed in", tone: "lime" };
  }

  return { label: connection.username ? "Not tested" : "No sign-in", tone: "neutral" };
}
