import { ExternalLink } from "lucide-react";
import { useTranslation } from "react-i18next";

import { cn } from "@/lib/utils";

import { isWebLink, toShownAddress } from "../utils/proofLink";

type ProofLinkProps = {
  /** The whole address, as it was saved. */
  url: string;
  className?: string;
};

/**
 * A link the learner put on a check. It shows the host first, on one line,
 * and opens in a new tab. An address that is not a web page stays plain text.
 */
export function ProofLink({ url, className }: ProofLinkProps) {
  const { t } = useTranslation();
  const address = <span className="truncate">{toShownAddress(url)}</span>;

  if (!isWebLink(url)) {
    return (
      <span className={cn("inline-flex min-w-0 text-[15px] leading-[22px] font-bold", className)}>
        {address}
      </span>
    );
  }
  return (
    <a
      href={url}
      target="_blank"
      rel="noopener noreferrer"
      className={cn(
        "-my-[11px] inline-flex min-h-11 min-w-0 items-center gap-1.5 px-0.5 text-[15px] leading-[22px] font-bold text-gold underline underline-offset-2 hover:opacity-80",
        className,
      )}
    >
      {address}
      <ExternalLink aria-hidden="true" className="size-3.5 shrink-0" strokeWidth={2.5} />
      <span className="sr-only">{t("coach.resources.newTab")}</span>
    </a>
  );
}
