/*
 * WhatsApp's Embedded Signup, as Meta documents it: Meta's JavaScript SDK
 * opens the signup with FB.login and the install's login configuration,
 * and hands back a code to exchange on the server. While the person goes
 * through it, Meta's window posts the signup's session info, a
 * WA_EMBEDDED_SIGNUP message whose FINISH event names the Messaging
 * account and the phone number that were shared. Both are needed to
 * connect the number, so a signup that ends without them is an error,
 * never guessed at.
 *
 * https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/implementation
 * https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/version-5
 */

/*
 * The Embedded Signup version the signup runs, the latest Meta offers.
 */
const signupVersion = "v5";

const sdkSource = "https://connect.facebook.net/en_US/sdk.js";

/*
 * WhatsAppSignup is what the signup handed back: the code to exchange, and
 * the account, number and portfolio Meta's session info named.
 */
export interface WhatsAppSignup {
  code: string;
  waba_id: string;
  phone_number_id: string;
  business_id?: string;
  coexistence: boolean;
}

/*
 * SignupCancelled is a signup the person closed before finishing.
 */
export class SignupCancelled extends Error {
  constructor() {
    super("Signup was closed.");
  }
}

/*
 * SignupFailed is a signup Meta reported as failed, or one that ended
 * without the account and number Meta's session info must name.
 */
export class SignupFailed extends Error {}

interface SessionInfo {
  phone_number_id?: string;
  messaging_account_ids?: string[];
  business_id?: string;
  is_on_biz_app?: boolean;
  error_message?: string;
  error_code?: string;
  session_id?: string;
}

interface SignupMessage {
  type?: string;
  event?: string;
  data?: SessionInfo;
}

interface LoginResponse {
  authResponse?: { code?: string } | null;
  status?: string;
}

interface FacebookSDK {
  init(options: { appId: string; autoLogAppEvents: boolean; xfbml: boolean; version: string }): void;
  login(callback: (response: LoginResponse) => void, options: Record<string, unknown>): void;
}

declare global {
  interface Window {
    FB?: FacebookSDK;
    fbAsyncInit?: () => void;
  }
}

let loading: Promise<FacebookSDK> | null = null;

/*
 * loadSDK loads Meta's SDK once and initializes it for the app.
 */
function loadSDK(appId: string, graphVersion: string): Promise<FacebookSDK> {
  if (loading) {
    return loading;
  }

  loading = new Promise<FacebookSDK>((resolve, reject) => {
    window.fbAsyncInit = () => {
      if (!window.FB) {
        reject(new SignupFailed("Meta's SDK did not load."));
        return;
      }
      window.FB.init({ appId, autoLogAppEvents: true, xfbml: true, version: graphVersion });
      resolve(window.FB);
    };

    const script = document.createElement("script");
    script.src = sdkSource;
    script.async = true;
    script.defer = true;
    script.crossOrigin = "anonymous";
    script.onerror = () => {
      loading = null;
      reject(new SignupFailed("Meta's SDK could not be loaded. Check that nothing blocks connect.facebook.net."));
    };
    document.body.appendChild(script);
  });

  return loading;
}

/*
 * fromFacebook reports whether a message came from facebook.com or one of
 * its subdomains over https, so a host that merely ends in the same
 * letters, such as evilfacebook.com, is turned away.
 */
export function fromFacebook(origin: string): boolean {
  try {
    const url = new URL(origin);

    return url.protocol === "https:" && (url.hostname === "facebook.com" || url.hostname.endsWith(".facebook.com"));
  } catch {
    return false;
  }
}

/*
 * readMessage reads Meta's session info message, or null for any other
 * message.
 */
function readMessage(event: MessageEvent): SignupMessage | null {
  if (!fromFacebook(event.origin)) {
    return null;
  }

  try {
    const data = (typeof event.data === "string" ? JSON.parse(event.data) : event.data) as SignupMessage;

    return data?.type === "WA_EMBEDDED_SIGNUP" ? data : null;
  } catch {
    return null;
  }
}

/*
 * runWhatsAppSignup runs Meta's Embedded Signup and resolves with what it
 * handed back. It rejects with SignupCancelled when the person closed it,
 * and with SignupFailed when Meta reported an error or did not name the
 * account and number.
 */
export async function runWhatsAppSignup(config: {
  app_id: string;
  config_id: string;
  graph_version: string;
}): Promise<WhatsAppSignup> {
  const sdk = await loadSDK(config.app_id, config.graph_version);

  return new Promise<WhatsAppSignup>((resolve, reject) => {
    let session: SignupMessage | null = null;

    const listen = (event: MessageEvent) => {
      const message = readMessage(event);
      if (message) {
        session = message;
      }
    };
    window.addEventListener("message", listen);

    sdk.login(
      (response) => {
        window.removeEventListener("message", listen);
        const code = response.authResponse?.code;
        const info = session?.data;

        if (session?.event === "ERROR") {
          reject(new SignupFailed(info?.error_message || "Meta reported an error during signup."));
          return;
        }
        if (!code) {
          reject(new SignupCancelled());
          return;
        }

        const account = info?.messaging_account_ids?.[0];
        const finished = session?.event === "FINISH" || session?.event === "FINISH_WHATSAPP_BUSINESS_APP_ONBOARDING";
        if (!finished || !account || !info?.phone_number_id) {
          reject(
            new SignupFailed(
              "Meta did not say which WhatsApp account and number were shared. Connect again and finish every step.",
            ),
          );
          return;
        }

        resolve({
          code,
          waba_id: account,
          phone_number_id: info.phone_number_id,
          business_id: info.business_id,
          coexistence: info.is_on_biz_app === true,
        });
      },
      {
        config_id: config.config_id,
        response_type: "code",
        override_default_response_type: true,
        extras: { setup: {}, version: signupVersion },
      },
    );
  });
}
