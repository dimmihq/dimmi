/* eslint-disable @next/next/no-img-element */
import { type HTMLAttributes, type Ref, useEffect, useState } from "react";
import { cx, sortCx } from "@/utils/cx";

/**
 * Figma source: Board UI → Avatar (styles Avatar/1…Avatar/26; used throughout
 * dashboard 1, node 3731:2932).
 *
 * Sizes used in the designs (px):
 *   xs = 20   breadcrumb workspace marks     (initials 10/15 semibold)
 *   sm = 24   table rows                     (initials 12/16 semibold)
 *   md = 32   sidebar workspace / team card  (initials 16/22 semibold)
 *   lg = 36   people cards                   (initials 18/24 semibold)
 *
 * Renders a photo when `src` is given, then the Gravatar of `email` when
 * one exists, otherwise centered initials on a tinted disc. A photo that
 * fails to load gives way to the next, so a dead address never shows as
 * a broken image; Gravatar answers 404 for an address it does not know. Initial tints from Figma:
 *   neutral → bg avatar/neutral/background, text text/secondary
 *   blue    → bg color/blue/300,    text color/blue/900
 *   lime    → bg color/lime/200,    text color/lime/700
 *   pink    → bg color/pink/200,    text color/pink/500
 */

type AvatarSize = "xs" | "sm" | "md" | "lg";
export type AvatarColor = "neutral" | "blue" | "lime" | "pink";

export interface AvatarProps extends HTMLAttributes<HTMLSpanElement> {
  size?: AvatarSize;
  color?: AvatarColor;
  /** Photo URL. Wins over `initials`. */
  src?: string;
  alt?: string;
  /** Email whose Gravatar shows when there is no `src`. */
  email?: string | null;
  /** Fallback initials, e.g. "M". */
  initials?: string;
  ref?: Ref<HTMLSpanElement>;
}

/** Pixels asked of Gravatar: twice the largest size, for sharp screens. */
const gravatarSide = 72;

const hashes = new Map<string, Promise<string>>();

/** Gravatar addresses that answered 404, so other avatars skip them. */
const missing = new Set<string>();

/** The Gravatar address of an email: SHA-256 of its trimmed, lowercased form. */
export function gravatarUrl(email: string): Promise<string> {
  const key = email.trim().toLowerCase();
  let hash = hashes.get(key);
  if (!hash) {
    hash = crypto.subtle.digest("SHA-256", new TextEncoder().encode(key)).then((digest) =>
      Array.from(new Uint8Array(digest), (b) => b.toString(16).padStart(2, "0")).join(""),
    );
    hashes.set(key, hash);
  }

  return hash.then((hex) => `https://gravatar.com/avatar/${hex}?d=404&s=${gravatarSide}`);
}

function useGravatar(email: string | null | undefined, wanted: boolean): string | undefined {
  const [url, setUrl] = useState<{ email: string; url: string } | null>(null);
  const address = wanted && email?.includes("@") ? email : undefined;

  useEffect(() => {
    if (!address || !globalThis.crypto?.subtle) {
      return;
    }
    let live = true;
    gravatarUrl(address).then(
      (found) => live && setUrl({ email: address, url: found }),
      () => undefined,
    );

    return () => {
      live = false;
    };
  }, [address]);

  return address && url?.email === address ? url.url : undefined;
}

const styles = sortCx({
  base: "inline-flex shrink-0 select-none items-center justify-center overflow-hidden rounded-full text-center align-middle transition-[width,height,font-size] duration-200 ease",
  size: {
    xs: "size-5 text-[10px] leading-[15px] font-semibold",
    sm: "size-6 text-caption-1-semibold tracking-normal",
    md: "size-8 text-headline-semibold",
    lg: "size-9 text-[18px] leading-6 font-semibold",
  },
  color: {
    neutral: "bg-avatar-neutral-background text-text-secondary",
    blue: "bg-blue-300 text-blue-900",
    lime: "bg-lime-200 text-lime-700",
    pink: "bg-pink-200 text-pink-500",
  },
});

export function Avatar({
  size = "md",
  color = "neutral",
  src,
  alt,
  email,
  initials,
  className,
  ref,
  ...props
}: AvatarProps) {
  const [failed, setFailed] = useState<string[]>([]);
  const own = src && !failed.includes(src) ? src : undefined;
  const gravatar = useGravatar(email, !own);
  const photo = own ?? (gravatar && !failed.includes(gravatar) && !missing.has(gravatar) ? gravatar : undefined);

  return (
    <span
      ref={ref}
      className={cx(styles.base, styles.size[size], styles.color[color], className)}
      {...props}
    >
      {photo ? (
        <img
          src={photo}
          onError={() => {
            if (photo === gravatar) {
              missing.add(photo);
            }
            setFailed((list) => [...list, photo]);
          }}
          alt={alt ?? ""}
          loading="lazy"
          decoding="async"
          className="size-full object-cover"
        />
      ) : (
        initials
      )}
    </span>
  );
}
