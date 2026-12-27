/*
 * The one way the app talks to a dimmi server. It calls the same API as
 * the dashboard with the same session cookie, and every failure comes
 * back as an ApiError carrying the server's stable code and its message.
 */
import { Platform } from "react-native";
import { deviceLanguage } from "../language";
import { cookiesToSend, keepCookies, session, signedOut } from "../session";
import { userAgent } from "../user-agent";

/*
 * ApiError is a request the server refused, or one that never reached it,
 * whose status is 0. Code is stable for programs; message is meant for
 * people. Fields maps each rejected field to its first message.
 */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fields: Record<string, string>;

  constructor(status: number, code: string, message: string, fields: Record<string, string> = {}) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.fields = fields;
  }
}

/*
 * messageOf says what went wrong in words for the person.
 */
export function messageOf(error: unknown): string {
  return error instanceof ApiError ? error.message : "Something went wrong. Try again in a moment.";
}

interface ErrorBody {
  code?: string;
  message?: string;
  errors?: Record<string, string[]> | unknown[];
}

function toApiError(status: number, body: ErrorBody | null): ApiError {
  const fields: Record<string, string> = {};
  const errors = body?.errors;
  for (const [field, messages] of Object.entries(errors && !Array.isArray(errors) ? errors : {})) {
    if (messages[0]) {
      fields[field] = messages[0];
    }
  }

  return new ApiError(
    status,
    body?.code ?? "unexpected_response",
    body?.message ?? "The server gave an answer the app doesn’t understand.",
    fields,
  );
}

/*
 * RequestOptions changes one call: workspace is sent in the
 * Dimmi-Workspace header, mutation in Dimmi-Client-Mutation-Id so the
 * app recognizes its own change when it comes back over realtime.
 */
export interface RequestOptions {
  workspace?: string;
  mutation?: string;
  headers?: Record<string, string>;
  signal?: AbortSignal;
}

interface Envelope<T> {
  data: T;
  meta?: { next_cursor?: string | null; prev_cursor?: string | null };
}

/*
 * authHeaders is what identifies the app to its own server, for requests
 * and for pictures the server keeps private.
 */
export function authHeaders(): Record<string, string> {
  const cookie = cookiesToSend();

  return {
    ...(cookie ? { Cookie: cookie } : {}),
    ...(Platform.OS === "web" ? {} : { "User-Agent": userAgent }),
  };
}

async function send(server: string, path: string, init: RequestInit): Promise<Response> {
  try {
    return await fetch(`${server}/api/v1${path}`, {
      ...init,
      credentials: Platform.OS === "web" ? "same-origin" : "omit",
    });
  } catch (error) {
    if (init.signal?.aborted) {
      throw error;
    }
    throw new ApiError(0, "unreachable", "Can’t reach the server. Check your connection and try again.");
  }
}

/*
 * requestBody sends one API call and returns the whole body, for lists
 * that put a cursor beside the data. A file is sent as it is; anything
 * else as JSON. A session that ended signs the app out.
 */
export async function requestBody<T>(
  method: string,
  path: string,
  body?: unknown,
  options: RequestOptions = {},
): Promise<Envelope<T>> {
  const { server } = session.get();
  const isFile = body instanceof Blob || body instanceof Uint8Array;
  const response = await send(server, path, {
    method,
    headers: {
      Accept: "application/json",
      "Accept-Language": deviceLanguage(),
      ...authHeaders(),
      ...(body !== undefined && !isFile ? { "Content-Type": "application/json" } : {}),
      ...(options.workspace ? { "Dimmi-Workspace": options.workspace } : {}),
      ...(options.mutation ? { "Dimmi-Client-Mutation-Id": options.mutation } : {}),
      ...options.headers,
    },
    body: body === undefined ? undefined : isFile ? (body as BodyInit) : JSON.stringify(body),
    signal: options.signal,
  });
  keepCookies(server, response.headers.get("set-cookie"));

  if (response.status === 204) {
    return { data: undefined as T };
  }
  const json: unknown = await response.json().catch(() => null);
  if (!response.ok) {
    if (response.status === 401 && session.get().signedIn && server === session.get().server) {
      signedOut();
    }
    throw toApiError(response.status, json as ErrorBody | null);
  }
  if (json === null || typeof json !== "object") {
    throw toApiError(response.status, null);
  }

  return json as Envelope<T>;
}

export async function request<T>(
  method: string,
  path: string,
  body?: unknown,
  options: RequestOptions = {},
): Promise<T> {
  return (await requestBody<T>(method, path, body, options)).data;
}
