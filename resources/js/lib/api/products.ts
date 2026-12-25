/*
 * The products Operator visits to take an article's screenshots, each
 * with the test account it signs in with. The password and the
 * authenticator key are written only: a connection answers with
 * has_password, never the password.
 */
import { queryOptions } from "@tanstack/react-query";

import { request, requestBody } from "./client";

export interface ProductConnection {
  id: string;
  object: "product_connection";
  name: string;
  address: string;
  sign_in_address: string | null;
  username: string | null;
  has_password: boolean;
  /* What the sign-in or the way around needs, in the admin's words. */
  instructions: string;
  /* Other hosts the product needs, such as its sign-in service. */
  hosts: string[];
  /* Whether Operator may fill in forms and save in the test account. */
  allow_changes: boolean;
  signed_in_at: string | null;
  /* Why the last visit could not sign in, or null. */
  last_error: string | null;
  last_error_at: string | null;
  created_at: string;
  updated_at: string;
}

/*
 * The body of POST /product-connections (name and address required) and
 * of PATCH /product-connections/{connection} (every field optional). An
 * empty password or authenticator key clears the stored one.
 */
export interface ProductConnectionInput {
  name?: string;
  address?: string;
  sign_in_address?: string;
  username?: string;
  password?: string;
  authenticator_key?: string;
  instructions?: string;
  hosts?: string[];
  allow_changes?: boolean;
}

export interface ProductConnections {
  data: ProductConnection[];
  /* Whether this install has a browser to visit products with. */
  browser_available: boolean;
}

export function productConnectionsKey(workspace: string) {
  return ["workspace", workspace, "product-connections"];
}

export function productConnectionsQuery(workspace: string) {
  return queryOptions({
    queryKey: productConnectionsKey(workspace),
    queryFn: () => requestBody<ProductConnections>("GET", "/product-connections", undefined, { workspace }),
  });
}

export function createProductConnection(workspace: string, body: ProductConnectionInput) {
  return request<ProductConnection>("POST", "/product-connections", body, { workspace });
}

export function updateProductConnection(workspace: string, connection: string, body: ProductConnectionInput) {
  return request<ProductConnection>("PATCH", `/product-connections/${connection}`, body, { workspace });
}

export function deleteProductConnection(workspace: string, connection: string) {
  return request<void>("DELETE", `/product-connections/${connection}`, undefined, { workspace });
}

/* Signs in for real, which can take a minute, and answers how the connection then stands. */
export function testProductConnection(workspace: string, connection: string) {
  return request<ProductConnection>("POST", `/product-connections/${connection}/tests`, undefined, { workspace });
}
