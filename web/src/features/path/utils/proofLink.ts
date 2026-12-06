import type { Proof } from "../api/types";

// The same rules as the Go service. Go checks every link again: this copy
// only lets the form speak up before a request is sent.

export const MAX_LINK_LENGTH = 2048;

/** Up to this many links the finished path shows all of them. */
export const PROOF_FOLD_AT = 6;

export type LinkProblem = "empty" | "notWeb" | "tooLong";

/** A typed link, checked: the address to save, or what is wrong with it. */
export type CheckedLink = { url: string; problem?: never } | { problem: LinkProblem; url?: never };

// "https:", "mailto:", but not the "example.com:" of "example.com:8080".
const HAS_SCHEME = /^[a-z][a-z0-9+.-]*:(?!\d)/i;
const STARTS_WITH_A_HOST = /^[^\s/?#:]+\.[^\s/?#:]+/;

/** True for an address a browser opens as a web page. Only these become a link. */
export function isWebLink(url: string): boolean {
  return /^https?:\/\//i.test(url);
}

function canParse(url: string): boolean {
  try {
    new URL(url);
    return true;
  } catch {
    return false;
  }
}

/**
 * Checks a link as it was typed. An address without "https://" in front, like
 * "github.com/you/tool", gets it: people leave it out all the time.
 */
export function checkLink(typed: string): CheckedLink {
  let url = typed.trim();
  if (url === "") return { problem: "empty" };
  if (!HAS_SCHEME.test(url)) {
    if (!STARTS_WITH_A_HOST.test(url)) return { problem: "notWeb" };
    url = `https://${url}`;
  }
  if (!isWebLink(url) || !canParse(url)) return { problem: "notWeb" };
  if (url.length > MAX_LINK_LENGTH) return { problem: "tooLong" };
  return { url };
}

/** An address as it is shown: the host first, without "https://", "www." or a last "/". */
export function toShownAddress(url: string): string {
  return url
    .replace(/^https?:\/\//i, "")
    .replace(/^www\./i, "")
    .replace(/\/$/, "");
}

export type ProofGroup = { moduleId: number; moduleName: string; items: Proof[] };

/**
 * The links of a path, grouped by module in the order Go gave them. With a
 * limit only the first links are kept, counted over all modules.
 */
export function toProofGroups(proof: Proof[], limit = proof.length): ProofGroup[] {
  const groups: ProofGroup[] = [];
  for (const item of proof.slice(0, limit)) {
    const last = groups.at(-1);
    if (last?.moduleId === item.moduleId) {
      last.items.push(item);
    } else {
      groups.push({ moduleId: item.moduleId, moduleName: item.moduleName, items: [item] });
    }
  }
  return groups;
}
