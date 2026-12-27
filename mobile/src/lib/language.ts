/*
 * deviceLanguage is the language the phone is set to, such as en-GB. The
 * server writes its messages in it and dictation listens in it.
 */
export function deviceLanguage(): string {
  return Intl.DateTimeFormat().resolvedOptions().locale || "en-US";
}
